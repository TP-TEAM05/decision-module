package redis

import (
	"context"
	"fmt"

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

func StoreCarData(vin string, carData string) {
	ctx := context.Background()
	var err = DB.LPush(ctx, vin, carData).Err()
	if err != nil {
		fmt.Println("Error adding car data to Redis:", err)
		return
	}
}

func HealthCheck() bool {
	ctx := context.Background()
	pong, err := DB.Ping(ctx).Result()
	if err != nil {
		fmt.Println("Redis health check failed")
		return false
	}
	fmt.Println("Redis health check passed: ", pong)
	return true
}
