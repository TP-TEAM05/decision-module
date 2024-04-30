package communication

import (
	"fmt"
	api "github.com/ReCoFIIT/integration-api"
	"go.einride.tech/pid"
	"math"
	"time"
)

type VehicleDatabase struct {
	vehicles   map[string]api.UpdateVehicleVehicle
	lastUpdate map[string]time.Time // New field to store last update time for each vehicle
}

var db VehicleDatabase
var pidC pid.Controller
var isDbCreated = false

func GetVehicle(vin string) (*api.UpdateVehicleVehicle, error) {
	vehicle, ok := db.vehicles[vin]
	if !ok {
		return nil, fmt.Errorf("vehicle with VIN %s not found", vin)
	}
	return &vehicle, nil
}

func SaveVehicle(connection *IntegrationModuleConnection, vehicle api.UpdateVehicleVehicle) {

	if !isDbCreated {
		db.vehicles = make(map[string]api.UpdateVehicleVehicle)
		db.lastUpdate = make(map[string]time.Time) // Initialize the lastUpdate map
		pidC = pid.Controller{
			Config: pid.ControllerConfig{
				ProportionalGain: 0.8,
				IntegralGain:     0.2,
				DerivativeGain:   0.001,
			},
		}
		isDbCreated = true
	}

	var elapsed time.Duration

	_, err := GetVehicle(vehicle.Vin)
	if err != nil { // There are no records of this car in the database

		/* JUST FOR USING WITH SIMULATOR */
		// if vehicle.Vin == "car1" {
		//	vehicle.IsControlledByUser = true
		// }

		db.vehicles[vehicle.Vin] = vehicle
		db.lastUpdate[vehicle.Vin] = time.Now()
		elapsed = 100 * time.Millisecond
	} else { // There is already a record of this car in the database
		delete(db.vehicles, vehicle.Vin)

		/* JUST FOR USING WITH SIMULATOR */
		// if vehicle.Vin == "car1" {
		// 	vehicle.IsControlledByUser = true
		// }

		db.vehicles[vehicle.Vin] = vehicle
		actualTime := time.Now()
		elapsed = actualTime.Sub(db.lastUpdate[vehicle.Vin])
		db.lastUpdate[vehicle.Vin] = actualTime
	}
	CreateDecision(connection, vehicle.Vin, elapsed)

}

func VehicleCount() int {
	return len(db.vehicles)
}

func CreateDecision(connection *IntegrationModuleConnection, vin string, elapsed time.Duration) {
	vehicleCount := VehicleCount()
	if vehicleCount == 2 {
		var vehicles []api.UpdateVehicleVehicle
		for _, vehicle := range db.vehicles {
			vehicles = append(vehicles, vehicle)
		}

		var targetVehicle api.UpdateVehicleVehicle
		var followingVehicle api.UpdateVehicleVehicle

		if vehicles[0].IsControlledByUser {
			targetVehicle = vehicles[0]
			followingVehicle = vehicles[1]
		} else {
			targetVehicle = vehicles[1]
			followingVehicle = vehicles[0]
		}

		if vin == followingVehicle.Vin {
			// Calculate new speed using PID-Controller
			pidC.Update(pid.ControllerInput{
				ReferenceSignal:  float64(targetVehicle.Speed),
				ActualSignal:     float64(followingVehicle.Speed),
				SamplingInterval: elapsed,
			})
			newSpeed := pidC.State.ControlSignal
			strNewSpeed := fmt.Sprintf("%.3f", newSpeed)
			pidC.Reset()

			// Calculate new angle (in degrees) using Stanley-Lateral-Control
			newAngle := StanleyLateralControl(targetVehicle, followingVehicle)
			absNewAngle := math.Abs(newAngle)
			proportionalNewAngle := absNewAngle / 35.0
			strProportionalNewAngle := fmt.Sprintf("%.3f", proportionalNewAngle)

			// Create decision message
			message := "<"
			if newAngle < 0 {
				message += "1" + "," + strNewSpeed + "," + strProportionalNewAngle + ">"
			} else {
				message += "0" + "," + strNewSpeed + "," + strProportionalNewAngle + ">"
			}

			// TESTING
			fmt.Println(message)
			fmt.Println(elapsed)

			// Sending update
			var vehicleDecision api.UpdateVehicleDecision
			vehicleDecision.Vin = followingVehicle.Vin
			vehicleDecision.Message = message

			select {
			case connection.OnDecisionUpdate <- vehicleDecision:
			default:
				<-connection.OnDecisionUpdate // Discard the oldest
				connection.OnDecisionUpdate <- vehicleDecision
			}
		}
	}
}

const (
	degreeToRadian = math.Pi / 180.0
)

// Constants for the vehicle dynamics
const (
	maxSteeringAngle = math.Pi * 35.0 / 180.0 // Maximum steering angle in radians (-35 degrees)
	kp               = 0.1                    // Proportional gain
	kd               = 0.01                   // Derivative gain
)

// State of the vehicle
type State struct {
	Longitude, Latitude, Direction, Velocity float64
}

func StanleyLateralControl(targetVehicle, followingVehicle api.UpdateVehicleVehicle) float64 {
	currentState := State{Longitude: float64(followingVehicle.Longitude), Latitude: float64(followingVehicle.Latitude), Direction: float64(followingVehicle.GpsDirection * degreeToRadian), Velocity: float64(followingVehicle.Speed)}
	targetState := State{Longitude: float64(targetVehicle.Longitude), Latitude: float64(targetVehicle.Latitude), Direction: float64(targetVehicle.GpsDirection * degreeToRadian), Velocity: float64(targetVehicle.Speed)}
	return StanleyControl(currentState, targetState) * 180.0 / math.Pi
}

// StanleyControl Stanley lateral controller
func StanleyControl(currentState, targetState State) float64 {
	// Convert longitude and latitude to x, y coordinates (for simplicity, consider a flat surface)
	currentX := math.Cos(currentState.Latitude) * currentState.Longitude
	currentY := math.Sin(currentState.Latitude) * currentState.Longitude
	targetX := math.Cos(targetState.Latitude) * targetState.Longitude
	targetY := math.Sin(targetState.Latitude) * targetState.Longitude

	// Compute the cross-track error (distance between vehicle and reference path)
	crossTrackError := math.Sqrt(math.Pow(currentX-targetX, 2) + math.Pow(currentY-targetY, 2))

	// Compute the heading error (difference between vehicle orientation and reference orientation)
	headingError := math.Atan2(targetY-currentY, targetX-currentX) - currentState.Direction

	// Ensure the heading error is within [-pi, pi]
	for headingError > math.Pi {
		headingError -= 2 * math.Pi
	}
	for headingError < -math.Pi {
		headingError += 2 * math.Pi
	}

	// Compute the desired steering angle using Stanley controller
	desiredSteeringAngle := headingError + math.Atan2(kp*crossTrackError, currentState.Velocity+kd*crossTrackError)

	// Limit the steering angle to within the range [-maxSteeringAngle, maxSteeringAngle]
	if desiredSteeringAngle > maxSteeringAngle {
		desiredSteeringAngle = maxSteeringAngle
	} else if desiredSteeringAngle < -maxSteeringAngle {
		desiredSteeringAngle = -maxSteeringAngle
	}

	return desiredSteeringAngle
}

func isVehicle1FollowingVehicle2(vehicle1, vehicle2 api.UpdateVehicleVehicle) bool {
	bearing1to2 := bearing(vehicle1, vehicle2)
	bearing2to1 := bearing(vehicle2, vehicle1)
	relativeBearing := bearing1to2 - bearing2to1
	distance := distanceBetween(vehicle1, vehicle2)

	directionDiff := math.Abs(float64(vehicle1.GpsDirection - vehicle2.GpsDirection))
	if directionDiff > 180 {
		directionDiff = 360 - directionDiff
	}

	if distance <= 0.015 && directionDiff <= 10 {
		if 0 <= vehicle1.GpsDirection && vehicle1.GpsDirection < 180 {
			if 0 < relativeBearing {
				return false
			} else {
				return true
			}
		} else {
			if 0 < relativeBearing {
				return true
			} else {
				return false
			}
		}
	} else {
		return false
	}
}

func bearing(vehicle1, vehicle2 api.UpdateVehicleVehicle) float64 {

	longitude1 := vehicle1.Longitude
	longitude2 := vehicle2.Longitude
	latitude1 := degreesToRadians(float64(vehicle1.Latitude))
	latitude2 := degreesToRadians(float64(vehicle2.Latitude))

	longDiff := degreesToRadians(float64(longitude2 - longitude1))
	y := math.Sin(longDiff) * math.Cos(latitude2)
	x := math.Cos(latitude1)*math.Sin(latitude2) - math.Sin(latitude1)*math.Cos(latitude2)*math.Cos(longDiff)

	bearing := radiansToDegrees(math.Atan2(y, x)) + 360
	return math.Mod(bearing, 360)
}

func distanceBetween(vehicle1, vehicle2 api.UpdateVehicleVehicle) float64 {
	const earthRadius = 6371 // Earth radius in kilometers
	dLat := degreesToRadians(float64(vehicle2.Latitude - vehicle1.Latitude))
	dLon := degreesToRadians(float64(vehicle2.Longitude - vehicle1.Longitude))
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(degreesToRadians(float64(vehicle1.Latitude)))*math.Cos(degreesToRadians(float64(vehicle2.Latitude)))*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	distance := earthRadius * c
	return distance
}

func degreesToRadians(deg float64) float64 {
	return deg * (math.Pi / 180)
}

func radiansToDegrees(rad float64) float64 {
	return rad * (180 / math.Pi)
}
