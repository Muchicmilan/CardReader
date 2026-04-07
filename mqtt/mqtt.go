package mqttclient

import (
	"CardReaderBackend/services"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type MQTTClient struct {
	Client              mqtt.Client
	ReadingService      *services.ReadingService
	UserService         *services.UserService
	NotificationService *services.NotificationService
}

func (m *MQTTClient) messageHandler(client mqtt.Client, msg mqtt.Message) {
	topic := msg.Topic()
	payload := string(msg.Payload())

	fmt.Printf("Received message: %s from topic: %s\n", payload, topic)

	parts := strings.Split(topic, "/")
	mac := parts[len(parts)-1]
	keycode := payload
	isValid := m.ReadingService.ValidateKeycode(keycode)
	err := m.ReadingService.CreateReadings(keycode, mac, isValid)
	if err != nil {
		log.Println("DB insert error:", err)
	}
	m.NotificationService.Notify()
	log.Println("Inserted readings successfully")

	responseTopic := fmt.Sprintf("/lock/to/set/state/%s", mac)
	responsePayload := "0"
	if isValid {
		responsePayload = "1"
		log.Printf("Card is valid, unlocking")

	}
	token := client.Publish(responseTopic, 1, false, responsePayload)
	if token.Wait() && token.Error() != nil {
		log.Printf("MQTT Publish Error: %v\n", token.Error())
	} else {
		fmt.Printf("Sent response: %s to topic: %s\n", responsePayload, responseTopic)
		if isValid {
			go func() {
				time.Sleep(5 * time.Second)
				client.Publish(responseTopic, 1, false, "0")
				fmt.Printf("Auto-Lock")
			}()
		}
	}
}

func InitMQTT(userService *services.UserService,
	readingService *services.ReadingService,
	notificationService *services.NotificationService,
) *MQTTClient {
	log.Println("Initializing MQTT client")
	opts := mqtt.NewClientOptions()
	opts.AddBroker(os.Getenv("MQTT_BROKER"))
	opts.SetClientID(os.Getenv("MQTT_CLIENT_ID"))
	opts.SetUsername(os.Getenv("MQTT_USER"))
	opts.SetPassword(os.Getenv("MQTT_PASS"))

	m := &MQTTClient{
		UserService:         userService,
		ReadingService:      readingService,
		NotificationService: notificationService,
	}

	opts.SetDefaultPublishHandler(m.messageHandler)

	m.Client = mqtt.NewClient(opts)

	if token := m.Client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal(token.Error())
	}
	m.Client.Subscribe("/lock/from/keycode/+", 1, nil)
	log.Println("Connected to MQTT broker")

	return m
}
