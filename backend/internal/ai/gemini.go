
// package ai

// import (
// 	"context"
// 	"fmt"
// 	"os"

// 	"google.golang.org/genai"
// )

// type GeminiClient struct {
// 	Client *genai.Client
// }

// func NewGeminiClient(ctx context.Context) (*GeminiClient, error) {
// 	apiKey := os.Getenv("GEMINI_API_KEY")

// 	if apiKey == "" {
// 		return nil, fmt.Errorf("GEMINI_API_KEY is not set")
// 	}

// 	client, err := genai.NewClient(ctx, &genai.ClientConfig{
// 		APIKey:  apiKey,
// 		Backend: genai.BackendGeminiAPI,
// 	})

// 	if err != nil {
// 		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
// 	}

// 	return &GeminiClient{
// 		Client: client,
// 	}, nil
// }

// func (g *GeminiClient) GenerateExplanation(
// 	ctx context.Context,
// 	prompt string,
// ) (string, error) {
// 	result, err := g.Client.Models.GenerateContent(
// 		ctx,
// 		"gemini-4-hydrogen",
// 		genai.Text(prompt),
// 		nil,
// 	)

// 	if err != nil {
// 		return "", fmt.Errorf("Gemini generation failed: %w", err)
// 	}

// 	return result.Text(), nil
// }
package ai

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	"google.golang.org/genai"
)

type GeminiClient struct {
	Client         *genai.Client
	PrimaryModel   string
	FallbackModels []string
}

func NewGeminiClient(ctx context.Context) (*GeminiClient, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY is not set")
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	primary := strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
	if primary == "" {
		primary = "gemini-4-hydrogen"
	}

	var fallbacks []string
	if rawFallbacks := strings.TrimSpace(os.Getenv("GEMINI_FALLBACK_MODELS")); rawFallbacks != "" {
		for _, m := range strings.Split(rawFallbacks, ",") {
			m = strings.TrimSpace(m)
			if m != "" && m != primary {
				fallbacks = append(fallbacks, m)
			}
		}
	} else {
		for _, def := range []string{"gemini-3.5-flash-lite", "gemini-3.8-flash"} {
			if def != primary {
				fallbacks = append(fallbacks, def)
			}
		}
	}

	return &GeminiClient{
		Client:         client,
		PrimaryModel:   primary,
		FallbackModels: fallbacks,
	}, nil
}

func isRetryableGeminiError(err error) bool {
	if err == nil {
		return false
	}
	var apiErr genai.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code == 503 || apiErr.Code == 429
	}
	return false
}

func (g *GeminiClient) generateWithRetry(
	ctx context.Context,
	model string,
	prompt string,
) (string, error) {
	const maxRetries = 4
	baseDelay := 500 * time.Millisecond

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return "", fmt.Errorf("request cancelled for model %s: %w", model, err)
		}

		result, err := g.Client.Models.GenerateContent(
			ctx,
			model,
			genai.Text(prompt),
			nil,
		)
		if err == nil {
			if result == nil {
				return "", fmt.Errorf("model %s returned nil response", model)
			}
			return result.Text(), nil
		}

		lastErr = err
		if !isRetryableGeminiError(err) || attempt == maxRetries {
			break
		}

		backoff := baseDelay * time.Duration(1<<attempt)
		jitter := time.Duration(rand.IntN(250)) * time.Millisecond
		wait := backoff + jitter

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return "", fmt.Errorf("context cancelled during backoff for model %s: %w", model, ctx.Err())
		case <-timer.C:
		}
	}

	return "", lastErr
}

func (g *GeminiClient) GenerateExplanation(
	ctx context.Context,
	prompt string,
) (string, error) {
	candidates := make([]string, 0, 1+len(g.FallbackModels))
	if g.PrimaryModel != "" {
		candidates = append(candidates, g.PrimaryModel)
	}
	candidates = append(candidates, g.FallbackModels...)

	var errs []error
	for _, model := range candidates {
		if ctx.Err() != nil {
			return "", fmt.Errorf("request cancelled: %w", ctx.Err())
		}

		text, err := g.generateWithRetry(ctx, model, prompt)
		if err == nil {
			return text, nil
		}
		errs = append(errs, fmt.Errorf("%s: %w", model, err))
	}

	return "", fmt.Errorf("Gemini generation failed across models: %w", errors.Join(errs...))
}