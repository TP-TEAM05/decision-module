package main

import (
	database "decision-module/services"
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

	connection := NewIntegrationModuleConnection(&serverAddress)
	connection.Establish()

	database.Init()

	// Send keep-alives and check whether subscription is active periodically
	go sendKeepAlives(connection, 10)

	// Handle vehicle subscriptions
	go maintainSubscription(connection, "vehicles", 10, 10)

	// Simulate notifications
	go simulateNotifications(connection, "chain_collision")

	// Debug for pprof
	log.Println(http.ListenAndServe("localhost:5050", nil))
}
