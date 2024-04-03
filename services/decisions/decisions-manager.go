package decisions

import (
	"decision-module/services/communication"

	api "github.com/ReCoFIIT/integration-api"
)

type Subscription struct {
	Connection *communication.IntegrationModuleConnection
	StopSignal chan bool
}

func (subscription *Subscription) Start() error {
	var err error
	err = subscription.WaitForUpdates()

	return err
}

func (subscription *Subscription) WaitForUpdates() error {
	for {
		vehiclesDatagram := <-subscription.Connection.OnUpdateVehicle

		var datagram = &api.UpdateVehicleDecisionDatagram{
			BaseDatagram: api.BaseDatagram{Type: "decision_update"},
			VehicleDecision: api.UpdateVehicleDecision{
				Timestamp: vehiclesDatagram.Timestamp,
				Vin:       vehiclesDatagram.Vehicle.Vin,
			},
		}

		subscription.Connection.WriteDatagram(datagram, true)
	}
}
