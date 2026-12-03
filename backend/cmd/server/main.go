package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Palak377/Kube-Pilot/internal/ai"
	"github.com/Palak377/Kube-Pilot/internal/database"
	"github.com/Palak377/Kube-Pilot/internal/kubernetes"
	"github.com/Palak377/Kube-Pilot/internal/mcp"
	"github.com/Palak377/Kube-Pilot/internal/services"
	"github.com/joho/godotenv"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file loaded; using process environment variables")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	geminiClient, err := ai.NewGeminiClient(ctx)
	if err != nil {
		log.Fatal("Failed to initialize Gemini: ", err)
	}

	clientset, err := kubernetes.NewClient()
	if err != nil {
		log.Fatalf("Failed to connect to Kubernetes: %v", err)
	}
	log.Println("Connected to Kubernetes successfully!")

	db, err := database.OpenMySQL(ctx)
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	defer db.Close()
	if err := database.RunMigrations(ctx, db); err != nil {
		log.Fatalf("Database migration failed: %v", err)
	}
	log.Println("Connected to MySQL and migrations completed")

	history := services.NewRestartHistory(db)
	go services.StartHistoryCollector(ctx, clientset, history, 15*time.Second)

	infrastructureHistory := services.NewInfrastructureHistory(db)
	go services.StartInfrastructureCollector(ctx, clientset, infrastructureHistory, 15*time.Second)

	server := sdk.NewServer(&sdk.Implementation{Name: "kubepilot", Version: "1.1.0"}, nil)
	mcp.RegisterTools(server, clientset, geminiClient, history, infrastructureHistory)

	handler := sdk.NewStreamableHTTPHandler(func(r *http.Request) *sdk.Server { return server }, nil)
	mux := http.NewServeMux()
	mux.Handle("/mcp", handler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Println("KubePilot MCP server running at http://localhost:8080/mcp")
		serverErr <- httpServer.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}
}
