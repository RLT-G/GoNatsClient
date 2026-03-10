package main

import (
	"fmt"
	"log"

	nats_client "github.com/RLT-G/GoNatsClient/pkg/nats"
)

const (
	natsURL = "nats://localhost:4222"
	subject = "test.topic"
	message = "Hello from Publisher!"
)

func main() {
	client, err := nats_client.New(natsURL)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}

	err = client.Publish(subject, []byte(message))
	if err != nil {
		log.Fatalf("failed to publish: %v", err)
	}

	fmt.Println("message published:", message)
}
