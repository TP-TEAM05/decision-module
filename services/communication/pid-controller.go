package communication

import (
	"fmt"
	"math"
	"time"

	"decision-module/services/redis"

	api "github.com/TP-TEAM05/integration-api"
	"github.com/getsentry/sentry-go"
	"go.einride.tech/pid"
)

var lastDecisionForVIN = make(map[string]time.Time)

var pidC pid.Controller

// GetVehicle retrieves vehicle data from Redis cache.
func GetVehicle(vin string) (*api.UpdateVehicleVehicle, error) {
	vehicle, err := redis.GetLatestVehicleData(vin)
	if err != nil {
		errorMsg := fmt.Sprintf("Error fetching vehicle %s from Redis: %v", vin, err)
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
		return nil, fmt.Errorf("vehicle with VIN %s not found or error retrieving: %w", vin, err)
	}
	if vehicle == nil {
		errorMsg := fmt.Sprintf("Vehicle with VIN %s not found in Redis", vin)
		sentry.CaptureMessage(errorMsg)
		return nil, fmt.Errorf("vehicle with VIN %s not found", vin)
	}
	return vehicle, nil
}

// SaveVehicle saves the incoming vehicle data to Redis and triggers decision logic.
func SaveVehicle(connection *IntegrationModuleConnection, vehicle api.UpdateVehicleVehicle) {
	now := time.Now()

	// 1. Get the previous update timestamp for calculating elapsed time
	previousTimestamp, err := redis.GetLastUpdateTimestamp(vehicle.Vin)
	if err != nil {
		fmt.Printf("Warning: Could not get last update timestamp for %s: %v\n", vehicle.Vin, err)
		sentry.CaptureException(fmt.Errorf("Could not get last update timestamp for %s: %w", vehicle.Vin, err))
	}

	// 2. Calculate elapsed time since last update for this VIN
	var elapsed time.Duration
	if !previousTimestamp.IsZero() {
		elapsed = now.Sub(previousTimestamp)
	} else {
		elapsed = 100 * time.Millisecond
	}

	// 3. Store the new vehicle data and update timestamp in Redis
	err = redis.SetLatestVehicleData(vehicle.Vin, vehicle)
	if err != nil {
		// Log the error, decision might be based on stale data if CreateDecision proceeds
		errorMsg := fmt.Sprintf("Failed to save vehicle data to Redis for VIN %s: %v", vehicle.Vin, err)
		fmt.Println(errorMsg)
		sentry.CaptureException(fmt.Errorf(errorMsg))
	}

	// 4. Trigger the decision logic
	CreateDecision(connection, elapsed)
}

// VehicleCount retrieves the number of active vehicles from Redis.
func VehicleCount() int {
	count, err := redis.GetActiveVehicleCount()
	if err != nil {
		// Log error, return 0 or handle appropriately
		errorMsg := fmt.Sprintf("Failed to get vehicle count from Redis: %v", err)
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
		return 0
	}
	return count
}

func CreateDecision(connection *IntegrationModuleConnection, elapsed time.Duration) {
	// Get all active VINs
	activeVINs, err := redis.GetAllActiveVehicleVINs()
	if err != nil {
		errorMsg := fmt.Sprintf("Failed to get active VINs for decision making: %v", err)
		fmt.Println(errorMsg)
		return
	}

	vehicleCount := len(activeVINs)
	if vehicleCount != 2 {
		// Decision logic currently only supports exactly 2 vehicles
		fmt.Printf("Decision logic requires 2 vehicles, found %d. Skipping decision.\n", vehicleCount)
		return
	}

	// Get data for both vehicles from Redis
	vehicle1, err1 := GetVehicle(activeVINs[0])
	vehicle2, err2 := GetVehicle(activeVINs[1])

	if err1 != nil || err2 != nil {
		errorMsg := fmt.Sprintf("Failed to retrieve data for both vehicles (%s, %s) for decision: %v, %v", activeVINs[0], activeVINs[1], err1, err2)
		fmt.Println(errorMsg)
		sentry.CaptureMessage(errorMsg)
		return
	}

	var targetVehicle *api.UpdateVehicleVehicle
	var followingVehicle *api.UpdateVehicleVehicle

	// Determine leader (target) and follower based on IsControlledByUser
	if vehicle1.IsControlledByUser {
		targetVehicle = vehicle1
		followingVehicle = vehicle2
	} else if vehicle2.IsControlledByUser {
		targetVehicle = vehicle2
		followingVehicle = vehicle1
	} else {
		// Ambiguous case: neither or both are user-controlled. Cannot determine roles.
		fmt.Println("Cannot determine target/following vehicle: IsControlledByUser flag not set correctly on one vehicle.")
		sentry.CaptureMessage("Ambiguous vehicle roles in CreateDecision")
		return
	}

	if followingVehicle.Vin != "" && targetVehicle.Vin != "" {
		// Target distance between vehicles in cm
		const targetDistance float64 = 30.0

		// Distance at which we start slowing down (double the target distance)
		const slowDownDistance float64 = 100.0

		// Minimum speed in km/h for the following vehicle
		const minSpeedKmh float64 = 3.0

		// Conservative distance for safety, we get the lowest value from the sensors
		currentDistance := float64(followingVehicle.FrontLidar)
		if float64(followingVehicle.FrontUltrasonic) < currentDistance {
			currentDistance = float64(followingVehicle.FrontUltrasonic)
		}

		var newSpeed float64 = 0

		if currentDistance <= slowDownDistance {
			// Too close! Set speed to 0 immediately
			newSpeed = 0
			pidC.Reset()
			fmt.Printf("Too close! %.2f m Setting speed to 0.", currentDistance/100)
		} else if currentDistance > slowDownDistance || float64(targetVehicle.Speed) > minSpeedKmh {
			// Calculate error (positive if too far, negative if too close)
			distanceError := currentDistance - targetDistance

			// Calculate new speed using PID-Controller for distance control
			pidC.Update(pid.ControllerInput{
				ReferenceSignal:  0,             // Target error is 0
				ActualSignal:     distanceError, // Current error
				SamplingInterval: elapsed,       // Use calculated elapsed time
			})

			// Get speed adjustment from PID
			// Invert because positive error means we should slow down
			speedAdjustment := -pidC.State.ControlSignal

			baseSpeed := float64(targetVehicle.Speed)
			if baseSpeed < minSpeedKmh {
				baseSpeed = minSpeedKmh
			}

			// Calculate new speed based on target vehicle's speed
			newSpeed = baseSpeed + speedAdjustment

			fmt.Printf("PID adjustment: %.2f for %s (error: %.2fcm) | distance: %.2f m\n",
				speedAdjustment, followingVehicle.Vin, distanceError, currentDistance/100)
		}

		// Ensure speed is not negative (no reverse capability)
		if newSpeed < 0 {
			newSpeed = 0
		} else if newSpeed > 10 { // Assuming 10 km/h is max speed
			newSpeed = 10
		}

		// Keep steering straight for platooning
		controlAngle := 90.0

		// Clamp control angle if necessary
		if controlAngle < 0 {
			controlAngle = 0
		} else if controlAngle > 180 {
			controlAngle = 180
		}

		// Create decision message (Format: "<SPEED,ANGLE>")
		message := fmt.Sprintf("<%.2f,%.0f>", newSpeed, controlAngle)
		fmt.Println("PID Control Signal:", message)

		var vehicleDecision api.UpdateVehicleDecision
		vehicleDecision.Vin = followingVehicle.Vin
		vehicleDecision.Message = message

		// Rate limit decision updates to 10Hz
		if lastDecisionForVIN[vehicleDecision.Vin].Add(100 * time.Millisecond).After(time.Now()) {
			return
		}

		select {
		case connection.OnDecisionUpdate <- vehicleDecision:
			lastDecisionForVIN[vehicleDecision.Vin] = time.Now()
			fmt.Printf("Sent decision update for VIN %s\n", vehicleDecision.Vin)
		default:
			// Channel buffer is full, discard the oldest message and try again
			<-connection.OnDecisionUpdate // Channel buffer is full, discard the oldest message and try again
			connection.OnDecisionUpdate <- vehicleDecision
			fmt.Printf("Decision update channel full. Discarded oldest, sent new for VIN %s\n", vehicleDecision.Vin)
			sentry.CaptureMessage("Decision update channel was full.")
		}
	} else {
		// The target vehicle was updated, no decision needed for the follower based on this update.
		fmt.Printf("Target vehicle %s updated. No decision needed for follower %s.\n", targetVehicle.Vin, followingVehicle.Vin)
	}
}

func MapRange(value, inMin, inMax, outMin, outMax float64) float64 {
	return outMin + (value-inMin)*(outMax-outMin)/(inMax-inMin)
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
	currentX := currentState.Latitude
	currentY := currentState.Longitude
	targetX := targetState.Latitude
	targetY := targetState.Longitude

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
