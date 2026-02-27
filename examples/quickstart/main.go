package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/RelayNetIO/relaynet-messaging-core/client"
)

func main() {
	ctx := context.Background()

	// Connect to RelayNet cluster
	conn, err := client.Connect(ctx, "relaynet://localhost:7423")
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}
	defer conn.Close()

	// Subscribe to topic
	sub, err := conn.Subscribe(ctx, "events.order.created")
	if err != nil {
		log.Fatal("Failed to subscribe:", err)
	}
	defer sub.Close()

	// Publish message
	msg := []byte(`{"order_id": "12345", "amount": 99.99}`)
	err = conn.Publish(ctx, "events.order.created", msg)
	if err != nil {
		log.Fatal("Failed to publish:", err)
	}

	fmt.Println("Message published successfully")

	// Consume messages
	go func() {
		for {
			select {
			case msg := <-sub.Messages():
				fmt.Printf("Received: %s\n", string(msg.Data))
				msg.Ack()
			case <-ctx.Done():
				return
			}
		}
	}()

	// Run for 30 seconds
	time.Sleep(30 * time.Second)
}