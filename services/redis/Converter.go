package redis

import (
	"encoding/json"
	"fmt"

	api "github.com/ReCoFIIT/integration-api"
)

func CarsFromJson(vehicleDataStrings []string) []api.UpdateVehicleVehicle {
	var vehicleData []api.UpdateVehicleVehicle
	for _, data := range vehicleDataStrings {
		var vd api.UpdateVehicleVehicle
		err := json.Unmarshal([]byte(data), &vd)
		if err != nil {
			fmt.Println("Error unmarshaling vehicle data:", err)
			continue
		}
		vehicleData = append(vehicleData, vd)
	}

	return vehicleData
}

func JsonFromCar(updateVehicleDatagram api.UpdateVehicleVehicle) []byte {
	carJson, err := json.Marshal(updateVehicleDatagram)
	if err != nil {
		fmt.Println("Error marshaling JSON:", err)
		return nil
	}

	return carJson
}
