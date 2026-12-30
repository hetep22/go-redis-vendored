// Package goredisvendored pins github.com/redis/go-redis/v9 and vendors it,
// along with all of its dependencies, into ./vendor so it can be built offline.
package goredisvendored

import "github.com/redis/go-redis/v9"

// NewClient returns a Redis client for a URL such as
// "redis://user:pass@localhost:6379/0" (see redis.ParseURL).
func NewClient(url string) (*redis.Client, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	return redis.NewClient(opt), nil
}
