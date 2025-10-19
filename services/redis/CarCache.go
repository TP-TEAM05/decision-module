package redis

import (
	"context"
	"fmt"
	"time"

	api "github.com/TP-TEAM05/integration-api"
	"github.com/getsentry/sentry-go"
	r "github.com/redis/go-redis/v9"
)

const (
	vehicleKeyPrefix       = "vehicle:"
	vehicleTimestampPrefix = "vehicle_last_update:"
	keyTTL                 = 30 * time.Minute // TTL for vehicle data in Redis
)

// SetLatestVehicleData stores the latest data for a specific vehicle VIN.
func SetLatestVehicleData(vin string, vehicle api.UpdateVehicleVehicle) error {
	ctx := context.Background()
	if DB == nil {
		return fmt.Errorf("redis client not initialized")
	}

	// Marshal vehicle data to JSON
	carData, err := JsonFromCar(vehicle)
	if err != nil {
		return fmt.Errorf("failed to marshal car data for VIN %s: %w", vin, err)
	}

	// Store the JSON data with a TTL
	key := vehicleKeyPrefix + vin
	err = DB.Set(ctx, key, carData, keyTTL).Err()
	if err != nil {
		errorMsg := fmt.Sprintf("Error setting vehicle data in Redis for VIN %s: %v", vin, err)
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
		return err
	}

	// Store the last update timestamp separately with the same TTL
	timestampKey := vehicleTimestampPrefix + vin
	err = DB.Set(ctx, timestampKey, time.Now().UTC().Format(time.RFC3339Nano), keyTTL).Err()
	if err != nil {
		errorMsg := fmt.Sprintf("Error setting vehicle timestamp in Redis for VIN %s: %v", vin, err)
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
	}

	return nil
}

// GetLatestVehicleData retrieves the latest data for a specific vehicle VIN.
func GetLatestVehicleData(vin string) (*api.UpdateVehicleVehicle, error) {
	ctx := context.Background()
	if DB == nil {
		return nil, fmt.Errorf("redis client not initialized")
	}

	key := vehicleKeyPrefix + vin
	jsonData, err := DB.Get(ctx, key).Bytes()

	if err == r.Nil {
		// Vehicle not found in cache (or expired)
		return nil, nil // Return nil, nil to indicate not found without error
	} else if err != nil {
		errorMsg := fmt.Sprintf("Error retrieving vehicle data from Redis for VIN %s: %v", vin, err)
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
		return nil, err
	}

	// Unmarshal the JSON data
	vehicle, err := CarFromJson(jsonData)
	if err != nil {
		// Error logged within CarFromJson
		return nil, fmt.Errorf("failed to unmarshal car data for VIN %s: %w", vin, err)
	}

	return vehicle, nil
}

// GetLastUpdateTimestamp retrieves the last update timestamp for a specific vehicle VIN.
func GetLastUpdateTimestamp(vin string) (time.Time, error) {
	ctx := context.Background()
	if DB == nil {
		return time.Time{}, fmt.Errorf("redis client not initialized")
	}

	timestampKey := vehicleTimestampPrefix + vin
	timestampStr, err := DB.Get(ctx, timestampKey).Result()

	if err == r.Nil {
		return time.Time{}, nil // No timestamp found (vehicle likely new or expired)
	} else if err != nil {
		errorMsg := fmt.Sprintf("Error retrieving timestamp from Redis for VIN %s: %v", vin, err)
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
		return time.Time{}, err
	}

	// Parse the timestamp
	timestamp, err := time.Parse(time.RFC3339Nano, timestampStr)
	if err != nil {
		errorMsg := fmt.Sprintf("Error parsing timestamp '%s' for VIN %s: %v", timestampStr, vin, err)
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
		return time.Time{}, err
	}

	return timestamp, nil
}

// GetAllActiveVehicleVINs retrieves all VINs currently stored (non-expired).
func GetAllActiveVehicleVINs() ([]string, error) {
	ctx := context.Background()
	if DB == nil {
		return nil, fmt.Errorf("redis client not initialized")
	}

	keys, err := DB.Keys(ctx, vehicleKeyPrefix+"*").Result()
	if err != nil {
		errorMsg := fmt.Sprintf("Error retrieving vehicle keys from Redis: %v", err)
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
		return nil, err
	}

	// Check if the vehicles are active (less than 5 seconds old)
	activeVINs := make([]string, 0)
	for _, key := range keys {
		timestampKey := vehicleTimestampPrefix + key[len(vehicleKeyPrefix):]
		timestampStr, err := DB.Get(ctx, timestampKey).Result()
		if err == r.Nil {
			// No timestamp found, vehicle likely new or expired
			continue
		} else if err != nil {
			errorMsg := fmt.Sprintf("Error retrieving timestamp from Redis for key %s: %v", key, err)
			fmt.Println(errorMsg)
			sentry.CaptureMessage(errorMsg)
			continue
		}
		timestamp, err := time.Parse(time.RFC3339Nano, timestampStr)
		if err != nil {
			errorMsg := fmt.Sprintf("Error parsing timestamp '%s' for key %s: %v", timestampStr, key, err)
			fmt.Println(errorMsg)
			sentry.CaptureMessage(errorMsg)
			continue
		}
		if time.Since(timestamp) < 5*time.Second {
			activeVINs = append(activeVINs, key[len(vehicleKeyPrefix):]) // Remove prefix to get VIN
		}
	}
	if len(activeVINs) == 0 {
		return nil, fmt.Errorf("no active vehicles found")
	}
	// Return the list of active VINs
	return activeVINs, nil
}

// GetActiveVehicleCount returns the number of active vehicles.
func GetActiveVehicleCount() (int, error) {
	ctx := context.Background()
	if DB == nil {
		return 0, fmt.Errorf("redis client not initialized")
	}

	// Using DBSize might count other keys, KEYS is more specific but potentially slow.
	keys, err := DB.Keys(ctx, vehicleKeyPrefix+"*").Result()
	if err != nil {
		errorMsg := fmt.Sprintf("Error retrieving vehicle keys count from Redis: %v", err)
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
		return 0, err
	}
	return len(keys), nil
}
