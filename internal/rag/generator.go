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

	"missay_Go_rag/internal/model"
)

type DashScopeLLM struct {
	APIKey     string
	BaseURL    string
	Model      string
	HTTPClient *http.Client
	MaxRetries int
}

func NewDashScopeLLM(apiKey string, baseURL string, model string, timeout time.Duration) *DashScopeLLM {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &DashScopeLLM{
		APIKey:  strings.TrimSpace(apiKey),
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		Model:   strings.TrimSpace(model),
		HTTPClient: &http.Client{
			Timeout: timeout,
		},
		MaxRetries: 2,
	}
}

func (c *DashScopeLLM) Generate(ctx context.Context, prompt string, opt model.GenerateOptions) (model.LLMResponse, error) {
	if c.APIKey == "" {
		return model.LLMResponse{}, fmt.Errorf("dashscope api key is required")
	}
	if c.BaseURL == "" {
		return model.LLMResponse{}, fmt.Errorf("dashscope base url is required")
	}
	modelName := c.Model
	if strings.TrimSpace(opt.Model) != "" {
		modelName = strings.TrimSpace(opt.Model)
	}
	if modelName == "" {
		return model.LLMResponse{}, fmt.Errorf("llm model is required")
	}

	maxTokens := opt.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 512
	}

	temperature := opt.Temperature
	if temperature <= 0 {
		temperature = 0.2
	}

	payload := map[string]any{
		"model": modelName,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"temperature": temperature,
		"max_tokens":  maxTokens,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return model.LLMResponse{}, err
	}

	var lastErr error
	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(body))
		if err != nil {
			return model.LLMResponse{}, err
		}
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
		req.Header.Set("Content-Type", "application/json")

		resp, err := c.HTTPClient.Do(req)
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
			lastErr = fmt.Errorf("llm request failed with status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
			time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return model.LLMResponse{}, fmt.Errorf("llm request failed with status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
		}

		var parsed struct {
			Model   string `json:"model"`
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
			Usage struct {
				TotalTokens int `json:"total_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal(respBody, &parsed); err != nil {
			return model.LLMResponse{}, fmt.Errorf("llm response decode failed: %w", err)
		}
		if len(parsed.Choices) == 0 {
			return model.LLMResponse{}, fmt.Errorf("llm response is empty")
		}

		return model.LLMResponse{
			Text:      strings.TrimSpace(parsed.Choices[0].Message.Content),
			Model:     parsed.Model,
			TokenUsed: parsed.Usage.TotalTokens,
		}, nil
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("llm request failed")
	}
	return model.LLMResponse{}, lastErr
}
