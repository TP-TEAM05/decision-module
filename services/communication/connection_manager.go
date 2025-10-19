package communication

import (
	"fmt"
	_ "net/http/pprof"
	"time"

	api "github.com/TP-TEAM05/integration-api"
	_ "github.com/joho/godotenv/autoload"
)

// Keeps the connection with Integration module alive and ensures there is a connection
func SendKeepAlives(connection *IntegrationModuleConnection, interval float32) {
	for {
		var datagram api.IDatagram

		// Connect
		datagram = &api.ConnectDatagram{
			BaseDatagram: api.BaseDatagram{Type: "connect"},
		}

		acknowledged := connection.WriteAcknowledgedDatagram(datagram, 3, true)
		if !acknowledged {
			fmt.Printf("Could not connect to %v\n", connection.ServerAddress)
			continue
		}

		// Start sending keep-alives
		for range time.Tick(time.Second * time.Duration(interval)) {
			// Keep Alive
			datagram = &api.KeepAliveDatagram{
				BaseDatagram: api.BaseDatagram{Type: "keepalive"},
			}

			acknowledged = connection.WriteAcknowledgedDatagram(datagram, 3, true)
			if !acknowledged {
				fmt.Printf("Could not send keep-alive to %v\n", connection.ServerAddress)
				break
			}
		}
	}
}

func MaintainSubscription(connection *IntegrationModuleConnection, subscriptionContent string, subscriptionInterval float32, checkInterval float32) {
	if connection == nil {
		panic("Connection cannot be nil")
	}

	var datagram api.IDatagram

	datagram = &api.SubscribeDatagram{
		BaseDatagram: api.BaseDatagram{
			Type: "subscribe",
		},
		Content:  subscriptionContent,
		Interval: subscriptionInterval,
	}

	for {
		// Subscribe
		acknowledged := connection.WriteAcknowledgedDatagram(datagram, 3, true)
		if !acknowledged {
			fmt.Printf("Could not subscribe to %v\n", connection.ServerAddress)
		}

		// Time to get first updates
		time.Sleep(time.Second * time.Duration(subscriptionInterval*2))

		// Check subscription is active
		for range time.Tick(time.Second * time.Duration(checkInterval)) {

			var lastDatagram api.IDatagram
			switch subscriptionContent {
			case "vehicles":
				if connection.LastOnUpdateVehiclesDatagram != nil {
					lastDatagram = connection.LastOnUpdateVehiclesDatagram
				}
			}

			if lastDatagram == nil {
				break
			}

			lastUpdateTime, err := time.Parse(api.TimestampFormat, lastDatagram.GetTimestamp())
			if err != nil {
				break
			}
			secondsSinceLastUpdate := float32(time.Now().Sub(lastUpdateTime).Seconds())
			if secondsSinceLastUpdate > subscriptionInterval*1.1 {
				break
			}
		}
	}
}
