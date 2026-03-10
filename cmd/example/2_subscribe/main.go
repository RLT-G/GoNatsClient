package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	nats_client "github.com/RLT-G/GoNatsClient/pkg/nats"
	"github.com/nats-io/nats.go"
)

const (
	natsURL = "nats://localhost:4222"
	subject = "test.topic"
)

func main() {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	client, err := nats_client.New(natsURL)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}

	err = client.Subscribe(subject, func(msg *nats.Msg) {
		fmt.Printf("received message: %s\n", string(msg.Data))
	})
	if err != nil {
		log.Fatalf("failed to subscribe: %v", err)
	}

	fmt.Println("listening on subject:", subject)

	fmt.Println("press ^C to exit...")
	<-sigCh
}
