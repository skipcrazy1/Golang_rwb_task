package storage

import (
	"context"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()
var RDB = redis.NewClient(&redis.Options{
	Addr: "redis:6379",
})
