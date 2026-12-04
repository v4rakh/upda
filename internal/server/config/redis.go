package config

import (
	"context"
	"fmt"
	"net"
	"strconv"

	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/redis/go-redis/v9"
)

// NewRedisClient creates and verifies a new Redis client connection.
//
// The client options are set directly rather than parsed from a redis:// DSN, so credentials need no URL
// escaping and can never reach a log through a parse error carrying the whole connection string.
func NewRedisClient(name string, lc *Lock) (*redis.Client, error) {
	if name == "" {
		return nil, service_error.ErrValidationNotBlank
	}
	if lc == nil {
		return nil, service_error.ErrValidationNotEmpty
	}

	c := redis.NewClient(&redis.Options{
		Network:    "tcp",
		Addr:       net.JoinHostPort(lc.RedisHost, strconv.Itoa(lc.RedisPort)),
		Username:   lc.RedisUsername,
		Password:   lc.RedisPassword,
		DB:         lc.RedisDbName,
		ClientName: name,
	})

	if err := c.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to REDIS: %w", err)
	}

	return c, nil
}
