package decisions

import (
	"decision-module/services/communication"

	api "github.com/TP-TEAM05/integration-api"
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
		updateVehicleDecision := <-subscription.Connection.OnDecisionUpdate

		var datagram = &api.UpdateVehicleDecisionDatagram{
			BaseDatagram: api.BaseDatagram{Type: "decision_update"},
			VehicleDecision: api.UpdateVehicleDecision{
				Vin:     updateVehicleDecision.Vin,
				Message: updateVehicleDecision.Message,
			},
		}

		subscription.Connection.WriteDatagram(datagram, true)
	}
}
