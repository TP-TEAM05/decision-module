package redis

import (
	"encoding/json"
	"fmt"

	"decision-module/models"
)

func CarsFromJson(vehicleDataStrings []string) []models.UpdateVehicleVehicle {
	var vehicleData []models.UpdateVehicleVehicle
	for _, data := range vehicleDataStrings {
		var vd models.UpdateVehicleVehicle
		err := json.Unmarshal([]byte(data), &vd)
		if err != nil {
			fmt.Println("Error unmarshaling vehicle data:", err)
			continue
		}
		vehicleData = append(vehicleData, vd)
	}

	return vehicleData
}

func JsonFromCar(updateVehicleDatagram models.UpdateVehicleVehicle) []byte {
	carJson, err := json.Marshal(updateVehicleDatagram)
	if err != nil {
		fmt.Println("Error marshaling JSON:", err)
		return nil
	}

	return carJson
}
