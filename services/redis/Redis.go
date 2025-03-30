package redis

import (
	"context"

	"github.com/getsentry/sentry-go"

	r "github.com/redis/go-redis/v9"
)

var DB *r.Client

func Init() {
	DB = r.NewClient(&r.Options{
		Addr:     "redis:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})
}

func GetDB() *r.Client {
	return DB
}

func HealthCheck() bool {
	ctx := context.Background()
	_, err := DB.Ping(ctx).Result()
	if err != nil {
		sentry.CaptureException(err)
		return false
	}
	return true
}
