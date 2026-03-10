package main

import (
	"fmt"
	"log"
	"time"

	nats_client "github.com/RLT-G/GoNatsClient/pkg/nats"
)

const (
	natsURL     = "nats://localhost:4222"
	subject     = "request.topic"
	requestData = "Ping"
	timeout     = 5 * time.Second
)

func main() {
	client, err := nats_client.New(natsURL)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}

	msg, err := client.Request(subject, []byte(requestData), timeout)
	if err != nil {
		log.Fatalf("request failed: %v", err)
	}

	fmt.Printf("request: %s\n", requestData)
	fmt.Printf("response: %s\n", string(msg.Data))
}
