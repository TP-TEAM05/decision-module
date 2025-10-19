package redis

import (
	"context"
	"os"
	"strconv"

	"github.com/getsentry/sentry-go"

	r "github.com/redis/go-redis/v9"
)

var DB *r.Client

const defaultRedisDB = 1 // Define the default DB number

func Init() {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "redis:6379" // Default address if not set in environment
	}

	redisPassword := os.Getenv("REDIS_PASSWORD") // Read password from env

	redisDBStr := os.Getenv("REDIS_DB")
	redisDB := defaultRedisDB
	if redisDBStr != "" {
		parsedDB, err := strconv.Atoi(redisDBStr)
		if err == nil {
			redisDB = parsedDB
		} else {
			// Log warning or handle error if DB number is invalid?
			// For now, we'll stick to the defaultRedisDB
		}
	}

	DB = r.NewClient(&r.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})

	if !HealthCheck() {
		// Log or handle the error that Redis is not reachable on init
		sentry.CaptureMessage("Failed to connect to Redis DB " + strconv.Itoa(redisDB) + " during initialization")
		panic("Failed to initialize Redis connection")
	}
}

func GetDB() *r.Client {
	return DB
}

func HealthCheck() bool {
	if DB == nil {
		sentry.CaptureMessage("Redis client is not initialized.")
		return false
	}
	ctx := context.Background()
	_, err := DB.Ping(ctx).Result()
	if err != nil {
		sentry.CaptureException(err)
		return false
	}
	return true
}
