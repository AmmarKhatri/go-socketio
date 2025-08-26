package main

import (
	"fmt"
	"time"

	"github.com/zishang520/socket.io-client-go/socket"
)

func main() {
	// Create socket client with default options
	client, err := socket.Connect("http://127.0.0.1:3000", nil)
	if err != nil {
		fmt.Printf("Error creating client: %v\n", err)
		return
	}

	// Handle connection events
	client.On("connect", func(...any) {
		fmt.Println("Connected to server!")

		// Start testing various request/response patterns
		go testPingPong(client)
		go testMessages(client)
		go testRequestResponse(client)
		go testBroadcast(client)
	})

	client.On("connect_error", func(data ...any) {
		fmt.Printf("Connection error: %v\n", data)
	})

	client.On("disconnect", func(data ...any) {
		fmt.Printf("Disconnected: %v\n", data)
	})

	// Handle server responses
	client.On("pong", func(data ...any) {
		fmt.Printf("Received pong: %v\n", data)
	})

	client.On("message_response", func(data ...any) {
		fmt.Printf("Received message response: %v\n", data)
	})

	client.On("response", func(data ...any) {
		fmt.Printf("Received response: %v\n", data)
	})

	client.On("broadcast_message", func(data ...any) {
		fmt.Printf("Received broadcast: %v\n", data)
	})

	// Client is already connected when using socket.Connect()

	// Keep client running
	select {}
}

func testPingPong(client *socket.Socket) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			fmt.Println("Sending ping...")
			client.Emit("ping", "Client ping message")
		}
	}
}

func testMessages(client *socket.Socket) {
	ticker := time.NewTicker(7 * time.Second)
	defer ticker.Stop()

	messageCount := 0
	for {
		select {
		case <-ticker.C:
			messageCount++
			message := fmt.Sprintf("Test message #%d from client", messageCount)
			fmt.Printf("Sending message: %s\n", message)
			client.Emit("message", message)
		}
	}
}

func testRequestResponse(client *socket.Socket) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	requestCount := 0
	for {
		select {
		case <-ticker.C:
			requestCount++
			requestId := fmt.Sprintf("req-%d-%d", requestCount, time.Now().Unix())
			fmt.Printf("Sending request: %s\n", requestId)
			client.Emit("request", requestId)
		}
	}
}

func testBroadcast(client *socket.Socket) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	broadcastCount := 0
	for {
		select {
		case <-ticker.C:
			broadcastCount++
			message := fmt.Sprintf("Broadcast message #%d", broadcastCount)
			fmt.Printf("Sending broadcast: %s\n", message)
			client.Emit("broadcast", message)
		}
	}
}
