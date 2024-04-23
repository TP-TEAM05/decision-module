# Decision Module

## Overview

The Decision Module is responsible for making decisions based on the data received from the cars. It subscribes to the car data updates and processes them to make informed decisions.

## Subscription Modes

The Decision Module can subscribe to car data updates in two modes:

- **Live Updates**: The module receives every update from the car as soon as it is available. This mode is useful for real-time decision making.
- **Periodic Updates**: The module receives updates at specified intervals. This mode is useful for decisions that do not require real-time data.

## Data Processing

The Decision Module processes the following car data:

- `Id`: The unique identifier of the car.
- `Vin`: The Vehicle Identification Number of the car.
- `IsControlledByUser`: A boolean indicating whether the car is currently being controlled by a user.
- `Longitude` and `Latitude`: The current geographical coordinates of the car.
- `GpsDirection`: The current direction of the car according to GPS.
- `FrontUltrasonic` and `RearUltrasonic`: The readings from the car's front and rear ultrasonic sensors.
- `FrontLidar`: The reading from the car's front Lidar sensor.
- `Speed`: The current speed of the car.
- `SpeedFrontLeft`, `SpeedFrontRight`, `SpeedRearLeft`: The speeds of the car's front left, front right, and rear left wheels.

## Subscription to Messages

To subscribe to messages, you need to create an instance of the `Subscription` struct and call its `Start` method. The `Start` method internally calls the `WaitForUpdates` method, which listens for updates from the car-integration module on the `OnUpdateVehicle` channel. The subscrption has different modes and content:

- **Live Updates**: Sends every update from the car as soon as it receives it.
- **Periodic Updates**: Sends the data only at periodic intervals that can be specified in the subscription 

In case of periodic updates, topic needs to be specified:
- **Car**
- **Network updates** 

## Sending Decision Updates

The `WaitForUpdates` method in the `Subscription` struct is responsible for sending decision updates to the car-integration module. It does this by creating an `UpdateVehicleDecisionDatagram` and sending it on the appropriate channel. The `SendDecisionUpdate` method of the `IntegrationModuleConnection` struct is used to send the decision update to the car-integration module.