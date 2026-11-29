
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Palak377/Kube-Pilot/internal/ai"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	gemini, err := ai.NewGeminiClient(ctx)
	if err != nil {
		log.Fatal(err)
	}

	response, err := gemini.GenerateExplanation(
		ctx,
		"Explain Kubernetes CrashLoopBackOff in simple English in 3 sentences.",
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(response)
}
