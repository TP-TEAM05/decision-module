package redis

import (
	"context"
	"fmt"
)

func StoreCarData(vin string, carData []byte) {
	ctx := context.Background()
	var err = DB.LPush(ctx, vin, carData).Err()
	if err != nil {
		fmt.Println("Error adding car data to Redis:", err)
		return
	}
}

func RetrieveCarData(vin string) ([]string, error) {
	ctx := context.Background()
	vehicleData, err := DB.LRange(ctx, vin, 0, -1).Result()
	if err != nil {
		fmt.Println("Error retrieving car data from Redis:", err)
		return nil, err
	}
	return vehicleData, nil
}
