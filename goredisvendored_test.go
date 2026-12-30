package goredisvendored

import (
	"context"
	"testing"
	"time"
)

func TestParseURL(t *testing.T) {
	c, err := NewClient("redis://user:secret@example.com:6380/3")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	o := c.Options()
	if o.Addr != "example.com:6380" || o.DB != 3 || o.Username != "user" {
		t.Fatalf("unexpected options: addr=%s db=%d user=%s", o.Addr, o.DB, o.Username)
	}
}

func TestPingNoServerFails(t *testing.T) {
	// Port 1 on localhost has nothing listening; Ping must return an error, not hang.
	c, err := NewClient("redis://127.0.0.1:1/0")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := c.Ping(ctx).Err(); err == nil {
		t.Fatal("expected error pinging a closed port")
	}
}
