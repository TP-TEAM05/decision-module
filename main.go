package main

import (
	"decision-module/services"
	//communication "decision-module/services/communication"
	"decision-module/services/communication"
	"decision-module/services/decisions"
	// decisions "decision-module/services/decisions"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
)

func main() {

	// --------- Subscribe to Integration Module ---------------
	ips, err := net.LookupIP("car-integration")
	if err != nil || len(ips) == 0 {
		fmt.Printf("Could not resolve or find hostname %v\n", err)
		os.Exit(1)
	}

	port := 6060
	serverAddress := net.UDPAddr{Port: port, IP: ips[0]}

	connection := communication.NewIntegrationModuleConnection(&serverAddress)
	connection.Establish()

	decision := decisions.Subscription{
		Connection: connection,
	}
	go decision.Start()

	// Handle vehicle subscriptions
	go communication.MaintainSubscription(connection, "live-updates", 5, 10)

	services.Register()

	// Send keep-alives and check whether subscription is active periodically
	go communication.SendKeepAlives(connection, 10)

	// Debug for pprof
	log.Println(http.ListenAndServe("localhost:5050", nil))
}
