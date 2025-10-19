package main

import (
	"decision-module/services"
	"decision-module/services/communication"
	"decision-module/services/decisions"

	"github.com/getsentry/sentry-go"

	"fmt"
	"net"
)

func main() {
	// --------- Register Services ---------------
	services.Register()

	// --------- Subscribe to Integration Module ---------------
	ips, err := net.LookupIP("car-integration")
	if err != nil || len(ips) == 0 {
		error := fmt.Errorf("[Decision Module]: Could not connect to car-integration %v", err)
		sentry.CaptureException(error)
		panic(error)
	}

	port := 6060
	serverAddress := net.UDPAddr{Port: port, IP: ips[0]}

	connection := communication.NewIntegrationModuleConnection(&serverAddress)
	connection.Establish()

	decision := decisions.Subscription{
		Connection: connection,
	}

	// Subscribe to live data updates from vehicles
	go communication.MaintainSubscription(connection, "live-updates", 5, 10)

	// Send keep-alives and check whether subscription is active periodically
	go communication.SendKeepAlives(connection, 10)

	decision.Start()
}
