package communication

import (
	"fmt"
	api "github.com/ReCoFIIT/integration-api"
	"go.einride.tech/pid"
	"math"
	"time"
)

type VehicleDatabase struct {
	vehicles map[string]api.UpdateVehicleVehicle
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
		pidC = pid.Controller{
			Config: pid.ControllerConfig{
				ProportionalGain: 0.8,
				IntegralGain:     0.2,
				DerivativeGain:   0.001,
			},
		}
		isDbCreated = true
	}
	_, err := GetVehicle(vehicle.Vin)
	if err != nil {
		newVehicle := api.UpdateVehicleVehicle{
			Id:                 vehicle.Id,
			Vin:                vehicle.Vin,
			IsControlledByUser: vehicle.IsControlledByUser,
			Longitude:          vehicle.Longitude,
			Latitude:           vehicle.Latitude,
			GpsDirection:       vehicle.GpsDirection,
			FrontUltrasonic:    vehicle.FrontUltrasonic,
			FrontLidar:         vehicle.FrontLidar,
			RearUltrasonic:     vehicle.RearUltrasonic,
			Speed:              vehicle.Speed,
			SpeedFrontLeft:     vehicle.SpeedFrontLeft,
			SpeedFrontRight:    vehicle.SpeedFrontRight,
			SpeedRearLeft:      vehicle.SpeedRearLeft,
			SpeedRearRight:     vehicle.SpeedRearRight,
		}

		/* JUST FOR USING WITH SIMULATOR */
		if newVehicle.Vin == "car1" {
			newVehicle.IsControlledByUser = true
		}

		db.vehicles[vehicle.Vin] = newVehicle
	} else {
		delete(db.vehicles, vehicle.Vin)
		newVehicle := api.UpdateVehicleVehicle{
			Id:                 vehicle.Id,
			Vin:                vehicle.Vin,
			IsControlledByUser: vehicle.IsControlledByUser,
			Longitude:          vehicle.Longitude,
			Latitude:           vehicle.Latitude,
			GpsDirection:       vehicle.GpsDirection,
			FrontUltrasonic:    vehicle.FrontUltrasonic,
			FrontLidar:         vehicle.FrontLidar,
			RearUltrasonic:     vehicle.RearUltrasonic,
			Speed:              vehicle.Speed,
			SpeedFrontLeft:     vehicle.SpeedFrontLeft,
			SpeedFrontRight:    vehicle.SpeedFrontRight,
			SpeedRearLeft:      vehicle.SpeedRearLeft,
			SpeedRearRight:     vehicle.SpeedRearRight,
		}

		/* JUST FOR USING WITH SIMULATOR */
		if newVehicle.Vin == "car1" {
			newVehicle.IsControlledByUser = true
		}

		db.vehicles[vehicle.Vin] = newVehicle
	}
	AdjustSpeed(connection)

}

func VehicleCount() int {
	return len(db.vehicles)
}

func AdjustSpeed(connection *IntegrationModuleConnection) {
	vehicleCount := VehicleCount()
	if vehicleCount == 2 {
		var vehicles []api.UpdateVehicleVehicle
		for _, vehicle := range db.vehicles {
			vehicles = append(vehicles, vehicle)
		}
		if vehicles[1].IsControlledByUser {
			// fmt.Println("Vehicle 0 is following Vehicle 1")
			pidC.Update(pid.ControllerInput{
				ReferenceSignal:  float64(vehicles[1].Speed),
				ActualSignal:     float64(vehicles[0].Speed),
				SamplingInterval: 100 * time.Millisecond,
			})

			// Calculate new Speed
			newVehicle0Speed := pidC.State.ControlSignal
			// To String
			strNewVehicle0Speed := fmt.Sprintf("%.3f", newVehicle0Speed)
			message := "<"
			pidC.Reset()

			// States for Stanley
			currentState := State{Longitude: float64(vehicles[0].Longitude), Latitude: float64(vehicles[0].Latitude), Direction: float64(vehicles[0].GpsDirection * degreeToRadian), Velocity: float64(vehicles[0].Speed)}
			targetState := State{Longitude: float64(vehicles[1].Longitude), Latitude: float64(vehicles[1].Latitude), Direction: float64(vehicles[1].GpsDirection * degreeToRadian), Velocity: float64(vehicles[1].Speed)}

			// Calculate Stanley
			desiredSteeringAngle := StanleyControl(currentState, targetState)
			// To degrees
			desiredDegrees := desiredSteeringAngle * 180.0 / math.Pi
			// To absolute value
			desiredDegreesAbs := math.Abs(desiredDegrees)
			// To proportion
			desiredDegreesProportion := desiredDegreesAbs / 35
			// To string
			strDesiredDegreesProportion := fmt.Sprintf("%.3f", desiredDegreesProportion)

			if desiredDegrees < 0 {
				message += "1" + "," + strNewVehicle0Speed + "," + strDesiredDegreesProportion + ">"
			} else {
				message += "0" + "," + strNewVehicle0Speed + "," + strDesiredDegreesProportion + ">"
			}

			fmt.Println(message)

			// Sending update
			var vehicleDecision api.UpdateVehicleDecision
			vehicleDecision.Vin = vehicles[0].Vin
			vehicleDecision.Message = message

			select {
			case connection.OnDecisionUpdate <- vehicleDecision:
			default:
				<-connection.OnDecisionUpdate // Discard the oldest
				connection.OnDecisionUpdate <- vehicleDecision
			}
		} else if vehicles[0].IsControlledByUser {
			// fmt.Println("Vehicle 1 is following Vehicle 0")
			pidC.Update(pid.ControllerInput{
				ReferenceSignal:  float64(vehicles[0].Speed),
				ActualSignal:     float64(vehicles[1].Speed),
				SamplingInterval: 100 * time.Millisecond,
			})

			// Calculate new Speed
			newVehicle1Speed := pidC.State.ControlSignal
			// To String
			strNewVehicle1Speed := fmt.Sprintf("%.3f", newVehicle1Speed)
			message := "<"
			pidC.Reset()

			// States for Stanley
			currentState := State{Longitude: float64(vehicles[1].Longitude), Latitude: float64(vehicles[1].Latitude), Direction: float64(vehicles[1].GpsDirection * degreeToRadian), Velocity: float64(vehicles[1].Speed)}
			targetState := State{Longitude: float64(vehicles[0].Longitude), Latitude: float64(vehicles[0].Latitude), Direction: float64(vehicles[0].GpsDirection * degreeToRadian), Velocity: float64(vehicles[0].Speed)}

			// Calculate Stanley
			desiredSteeringAngle := StanleyControl(currentState, targetState)
			// To degrees
			desiredDegrees := desiredSteeringAngle * 180.0 / math.Pi
			// To absolute value
			desiredDegreesAbs := math.Abs(desiredDegrees)
			// To proportion
			desiredDegreesProportion := desiredDegreesAbs / 35
			// To string
			strDesiredDegreesProportion := fmt.Sprintf("%.3f", desiredDegreesProportion)

			if desiredDegrees < 0 {
				message += "1" + "," + strNewVehicle1Speed + "," + strDesiredDegreesProportion + ">"
			} else {
				message += "0" + "," + strNewVehicle1Speed + "," + strDesiredDegreesProportion + ">"
			}

			fmt.Println(message)

			var vehicleDecision api.UpdateVehicleDecision
			vehicleDecision.Vin = vehicles[1].Vin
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
