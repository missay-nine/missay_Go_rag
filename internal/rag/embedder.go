package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type DashScopeEmbedder struct {
	APIKey     string
	BaseURL    string
	Model      string
	HTTPClient *http.Client
	MaxRetries int
}

func NewDashScopeEmbedder(apiKey string, baseURL string, model string, timeout time.Duration) *DashScopeEmbedder {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &DashScopeEmbedder{
		APIKey:  strings.TrimSpace(apiKey),
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		Model:   strings.TrimSpace(model),
		HTTPClient: &http.Client{
			Timeout: timeout,
		},
		MaxRetries: 2,
	}
}

func (e *DashScopeEmbedder) EmbedTexts(ctx context.Context, texts []string) ([][]float64, error) {
	if e.APIKey == "" {
		return nil, fmt.Errorf("dashscope api key is required")
	}
	if e.BaseURL == "" {
		return nil, fmt.Errorf("dashscope base url is required")
	}
	if e.Model == "" {
		return nil, fmt.Errorf("embedding model is required")
	}
	if len(texts) == 0 {
		return [][]float64{}, nil
	}

	payload := map[string]any{
		"model": e.Model,
		"input": texts,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt <= e.MaxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.BaseURL+"/embeddings", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+e.APIKey)
		req.Header.Set("Content-Type", "application/json")

		resp, err := e.HTTPClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		respBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("embedding request failed with status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
			time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("embedding request failed with status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
		}

		var parsed struct {
			Data []struct {
				Embedding []float64 `json:"embedding"`
				Index     int       `json:"index"`
			} `json:"data"`
		}
		if err := json.Unmarshal(respBody, &parsed); err != nil {
			return nil, fmt.Errorf("embedding response decode failed: %w", err)
		}
		if len(parsed.Data) == 0 {
			return nil, fmt.Errorf("embedding response is empty")
		}

		vectors := make([][]float64, len(parsed.Data))
		for _, item := range parsed.Data {
			if item.Index < 0 || item.Index >= len(parsed.Data) {
				return nil, fmt.Errorf("embedding response index out of range: %d", item.Index)
			}
			vectors[item.Index] = item.Embedding
		}

		// Fallback for providers that omit stable index.
		for i := range vectors {
			if len(vectors[i]) == 0 && i < len(parsed.Data) {
				vectors[i] = parsed.Data[i].Embedding
			}
			if len(vectors[i]) == 0 {
				return nil, fmt.Errorf("missing embedding at index %d", i)
			}
		}

		return vectors, nil
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("embedding request failed")
	}
	return nil, lastErr
}
