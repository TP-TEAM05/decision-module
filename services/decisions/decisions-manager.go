package decisions

import (
	models "decision-module/models"
	"decision-module/services/communication"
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

		var datagram = &models.UpdateVehicleDecisionDatagram{
			BaseDatagram: models.BaseDatagram{Type: "decision_update"},
			VehicleDecision: models.UpdateVehicleDecision{
				Timestamp: vehiclesDatagram.Timestamp,
				Vin:       vehiclesDatagram.Vehicle.Vin,
			},
		}

		subscription.Connection.WriteDatagram(datagram, true)
	}
}
