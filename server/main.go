package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zishang520/socket.io/socket"
)

func main() {
	// Create a new Socket.IO server
	io := socket.NewServer(nil, nil)

	// Handle connection events
	io.On("connection", func(clients ...any) {
		client := clients[0].(*socket.Socket)
		
		fmt.Printf("Client connected: %s\n", client.Id())

		// Handle ping requests
		client.On("ping", func(datas ...any) {
			fmt.Printf("Received ping from %s: %v\n", client.Id(), datas)
			client.Emit("pong", "Server pong response")
		})

		// Handle custom message events
		client.On("message", func(datas ...any) {
			fmt.Printf("Received message from %s: %v\n", client.Id(), datas)
			
			// Echo the message back
			response := map[string]interface{}{
				"type": "echo",
				"original": datas,
				"timestamp": time.Now().Unix(),
			}
			client.Emit("message_response", response)
		})

		// Handle request-response pattern
		client.On("request", func(datas ...any) {
			fmt.Printf("Received request from %s: %v\n", client.Id(), datas)
			
			if len(datas) > 0 {
				requestData := datas[0]
				response := map[string]interface{}{
					"status": "success",
					"request_id": requestData,
					"server_response": "This is a server response to your request",
					"client_id": client.Id(),
				}
				client.Emit("response", response)
			}
		})

		// Handle broadcast requests
		client.On("broadcast", func(datas ...any) {
			fmt.Printf("Broadcasting message from %s: %v\n", client.Id(), datas)
			
			// Broadcast to all connected clients
			io.Emit("broadcast_message", map[string]interface{}{
				"sender": client.Id(),
				"message": datas,
			})
		})

		// Handle disconnect
		client.On("disconnect", func(reason ...any) {
			fmt.Printf("Client disconnected: %s, reason: %v\n", client.Id(), reason)
		})
	})

	// Set up HTTP routes
	http.Handle("/socket.io/", io.ServeHandler(nil))
	
	// Serve static files for testing
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`
<!DOCTYPE html>
<html>
<head>
    <title>Socket.IO Test Server</title>
</head>
<body>
    <h1>Socket.IO Test Server Running</h1>
    <p>Server is running on port 3000</p>
    <p>Socket.IO endpoint: /socket.io/</p>
</body>
</html>
		`))
	})

	// Start server
	fmt.Println("Socket.IO server starting on :3000")
	go func() {
		if err := http.ListenAndServe(":3000", nil); err != nil {
			log.Fatal("Server failed to start:", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	fmt.Println("Server shutting down...")
}