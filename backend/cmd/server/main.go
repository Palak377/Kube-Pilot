
package main

import (
    "context"
    "log"
    "net/http"

    "github.com/Palak377/Kube-Pilot/internal/ai"
    "github.com/Palak377/Kube-Pilot/internal/kubernetes"
    "github.com/Palak377/Kube-Pilot/internal/mcp"
    sdk "github.com/modelcontextprotocol/go-sdk/mcp"
    "github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	ctx := context.Background()

	geminiClient, err := ai.NewGeminiClient(ctx)
	if err != nil {
		log.Fatal("Failed to initialize Gemini: ", err)
	}
	// Connect to Kubernetes.
	clientset, err := kubernetes.NewClient()
	if err != nil {
		log.Fatalf("Failed to connect to Kubernetes: %v", err)
	}

	log.Println("Connected to Kubernetes successfully!")

	// Create the MCP server.
	server := sdk.NewServer(
		&sdk.Implementation{
			Name:    "kubepilot",
			Version: "1.0.0",
		},
		nil,
	)

	// Register Kubernetes MCP tools.
	mcp.RegisterTools(server, clientset, geminiClient)

	// Create the HTTP handler for MCP.
	handler := sdk.NewStreamableHTTPHandler(
		func(r *http.Request) *sdk.Server {
			return server
		},
		nil,
	)

	// Start the HTTP server.
	http.Handle("/mcp", handler)

	log.Println("KubePilot MCP server running at http://localhost:8080/mcp")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
