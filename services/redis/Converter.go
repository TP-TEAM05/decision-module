package redis

import (
	"encoding/json"
	"fmt"

	api "github.com/TP-TEAM05/integration-api"
	"github.com/getsentry/sentry-go"
)

// CarFromJson unmarshals a single vehicle data from JSON bytes.
func CarFromJson(jsonData []byte) (*api.UpdateVehicleVehicle, error) {
	if len(jsonData) == 0 {
		return nil, fmt.Errorf("cannot unmarshal empty data")
	}
	var vd api.UpdateVehicleVehicle
	err := json.Unmarshal(jsonData, &vd)
	if err != nil {
		errorMsg := fmt.Sprintf("Error unmarshaling single vehicle data: %v. Data: %s", err, string(jsonData))
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
		return nil, err
	}
	return &vd, nil
}

// JsonFromCar marshals a vehicle struct to JSON bytes.
func JsonFromCar(vehicle api.UpdateVehicleVehicle) ([]byte, error) {
	carJson, err := json.Marshal(vehicle)
	if err != nil {
		errorMsg := fmt.Sprintf("Error marshaling vehicle to JSON: %v", err)
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
		return nil, err
	}
	return carJson, nil
}
