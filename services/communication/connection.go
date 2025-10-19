package communication

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	api "github.com/TP-TEAM05/integration-api"
	"github.com/getsentry/sentry-go"
)

type IConnection interface {
	Establish()
	ProcessDatagram(data []byte)
	WriteDatagram(datagram api.IDatagram)
	WriteAcknowledgedDatagram(datagram api.IDatagram, retries int) bool
}

type IntegrationModuleConnection struct {
	sync.Mutex
	UDPConn           *net.UDPConn
	ServerAddress     *net.UDPAddr
	NextSendIndex     int
	LastReceivedIndex int

	// To check whether the subscription works
	LastOnUpdateVehiclesDatagram *api.UpdateVehiclesDatagram
	LastOnUpdateVehicleDatagram  *api.UpdateVehicleDatagram

	// Received datagrams
	OnUpdateVehicles chan api.UpdateVehiclesDatagram
	OnUpdateVehicle  chan api.UpdateVehicleDatagram
	OnDecisionUpdate chan api.UpdateVehicleDecision
	OnArea           chan api.AreaDatagram

	// Maps indexes of sent diagrams to channels waiting for their acknowledgement
	AcknowledgeWaiters map[int]chan bool

	Quit chan bool
}

func NewIntegrationModuleConnection(addr *net.UDPAddr) *IntegrationModuleConnection {
	connection := &IntegrationModuleConnection{
		ServerAddress:      addr,
		NextSendIndex:      0,
		LastReceivedIndex:  -1,
		AcknowledgeWaiters: make(map[int]chan bool),
		OnUpdateVehicles:   make(chan api.UpdateVehiclesDatagram, 20), // TODO constant
		OnUpdateVehicle:    make(chan api.UpdateVehicleDatagram, 20),
		OnDecisionUpdate:   make(chan api.UpdateVehicleDecision, 20),
		OnArea:             make(chan api.AreaDatagram, 20), // TODO constant
		Quit:               make(chan bool),
	}
	var err error
	connection.UDPConn, err = net.DialUDP("udp", nil, connection.ServerAddress)

	if err != nil {
		fmt.Printf("Error initializing UDP connection: %v\n", err)
		return nil
	}

	return connection
}

func (connection *IntegrationModuleConnection) Establish() {
	go func() {
		readBuffer := make([]byte, 65536)

		for {
			readBufferLength, err := connection.UDPConn.Read(readBuffer)
			data := readBuffer[:readBufferLength]

			// fmt.Printf("Read a message %s ... \n", data[:min(len(data), 128)])
			if err != nil {
				fmt.Printf("Error reading message %v\n", err)
				sentry.CaptureException(err)
				continue
			}

			connection.ProcessDatagram(data, true)

			select {
			case <-connection.Quit:
				break
			default:
			}
		}
	}()
}

func (connection *IntegrationModuleConnection) WriteDatagram(datagram api.IDatagram, safe bool) {
	if safe {
		connection.Lock()
		defer connection.Unlock()
	}

	datagram.SetTimestamp(time.Now().UTC().Format(api.TimestampFormat))
	datagram.SetIndex(connection.NextSendIndex)

	data, err := json.Marshal(datagram)
	if err != nil {
		error := fmt.Errorf("[Decision module]: Error marshalling datagram in WriteDatagram %v\n", err)
		sentry.CaptureException(error)
	}
	_, _ = connection.UDPConn.Write(data)
	connection.NextSendIndex++
	// fmt.Printf("Sending message to %v: %s\n", connection.ServerAddress, data[:min(len(data), 256)])
}

func (connection *IntegrationModuleConnection) ProcessDatagram(data []byte, safe bool) {
	if safe {
		connection.Lock()
		defer connection.Unlock()
	}

	// Parse data to JSON
	var datagram api.BaseDatagram
	err := json.Unmarshal(data, &datagram)
	if err != nil {
		error := fmt.Errorf("[Decision module]: Error parsing JSON Datagram %v\n", err)
		sentry.CaptureException(error)
		return
	}

	// Throw away old datagrams
	if datagram.Index <= connection.LastReceivedIndex {
		return
	}

	switch datagram.Type {

	case "acknowledge":
		var acknowledgeDatagram api.AcknowledgeDatagram
		_ = json.Unmarshal(data, &acknowledgeDatagram)

		// Check if anyone is waiting for this
		channel, ok := connection.AcknowledgeWaiters[acknowledgeDatagram.AcknowledgingIndex]
		if ok {
			select {
			case channel <- true:
			default:
			}
		}

	case "update_vehicle_decision":
		var updateVehiclesDatagram api.UpdateVehiclesDatagram
		_ = json.Unmarshal(data, &updateVehiclesDatagram)
		connection.LastOnUpdateVehiclesDatagram = &updateVehiclesDatagram
		select {
		case connection.OnUpdateVehicles <- updateVehiclesDatagram:
		default:
			<-connection.OnUpdateVehicles // Discard oldest
			connection.OnUpdateVehicles <- updateVehiclesDatagram
		}

	case "update_vehicle_position":
		var updateVehicleDatagram api.UpdateVehicleDatagram
		_ = json.Unmarshal(data, &updateVehicleDatagram)
		connection.LastOnUpdateVehicleDatagram = &updateVehicleDatagram

		//redis.StoreCarData(updateVehicleDatagram.Vehicle.Vin, redis.JsonFromCar(updateVehicleDatagram.Vehicle))
		SaveVehicle(connection, updateVehicleDatagram.Vehicle)

	default:
		message := fmt.Sprintf("Unknown datagram type: %s\n", datagram.Type)
		sentry.CaptureMessage(message)
	}

	connection.LastReceivedIndex = datagram.Index
}

func (connection *IntegrationModuleConnection) WriteAcknowledgedDatagram(datagram api.IDatagram, retries int, safe bool) bool {
	remainingTries := retries
	for remainingTries > 0 {
		remainingTries--

		// Send datagram
		connection.WriteDatagram(datagram, safe)

		acknowledgeWaiterChannel := make(chan bool)

		if safe {
			connection.Lock()
		}
		connection.AcknowledgeWaiters[datagram.GetIndex()] = acknowledgeWaiterChannel
		if safe {
			connection.Unlock()
		}

		acknowledged := false

		select {
		case acknowledged = <-acknowledgeWaiterChannel:
		case <-time.After(2 * time.Second): // TODO constant
		}

		// Cleanup waiter channel
		if safe {
			connection.Lock()
		}
		delete(connection.AcknowledgeWaiters, datagram.GetIndex())
		if safe {
			connection.Unlock()
		}

		return acknowledged
	}

	return false
}
