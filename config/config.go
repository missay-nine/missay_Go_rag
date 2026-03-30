package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	defaultHTTPPort       = "8080"
	defaultEmbeddingModel = "text-embedding-v3"
	defaultChatModel      = "qwen-plus"
	defaultDashScopeURL   = "https://dashscope.aliyuncs.com/compatible-mode/v1" // compatible-mode
	defaultDataDir        = "data"
	defaultTopK           = 5
	defaultMinScore       = 0.15
	defaultChunkSize      = 300
	defaultChunkOverlap   = 50
	defaultRequestTimeout = 30
)

type AppConfig struct {
	HTTPPort         string
	DashScopeAPIKey  string
	DashScopeBaseURL string
	EmbeddingModel   string
	ChatModel        string
	DataDir          string
	DocsDir          string
	MetadataPath     string
	DefaultTopK      int
	DefaultMinScore  float64
	ChunkSize        int
	ChunkOverlap     int
	RequestTimeout   time.Duration
}

func Load() (AppConfig, error) {
	cfg := AppConfig{
		HTTPPort:         getEnv("APP_HTTP_PORT", defaultHTTPPort),
		DashScopeAPIKey:  strings.TrimSpace(os.Getenv("DASHSCOPE_API_KEY")),
		DashScopeBaseURL: getEnv("DASHSCOPE_BASE_URL", defaultDashScopeURL),
		EmbeddingModel:   getEnv("DASHSCOPE_EMBEDDING_MODEL", defaultEmbeddingModel),
		ChatModel:        getEnv("DASHSCOPE_CHAT_MODEL", defaultChatModel),
		DataDir:          getEnv("DATA_DIR", defaultDataDir),
	}

	if cfg.DashScopeAPIKey == "" {
		return AppConfig{}, fmt.Errorf("DASHSCOPE_API_KEY is required")
	}

	var err error
	if cfg.DefaultTopK, err = getEnvInt("RAG_TOP_K", defaultTopK); err != nil {
		return AppConfig{}, err
	}
	if cfg.DefaultMinScore, err = getEnvFloat("RAG_MIN_SCORE", defaultMinScore); err != nil {
		return AppConfig{}, err
	}
	if cfg.ChunkSize, err = getEnvInt("RAG_CHUNK_SIZE", defaultChunkSize); err != nil {
		return AppConfig{}, err
	}
	if cfg.ChunkOverlap, err = getEnvInt("RAG_CHUNK_OVERLAP", defaultChunkOverlap); err != nil {
		return AppConfig{}, err
	}

	timeoutSec, err := getEnvInt("HTTP_TIMEOUT_SEC", defaultRequestTimeout)
	if err != nil {
		return AppConfig{}, err
	}
	cfg.RequestTimeout = time.Duration(timeoutSec) * time.Second

	cfg.DocsDir = getEnv("DATA_DOCS_DIR", filepath.Join(cfg.DataDir, "docs"))
	cfg.MetadataPath = getEnv("DATA_METADATA_PATH", filepath.Join(cfg.DataDir, "metadata", "documents.json"))

	if cfg.DefaultTopK <= 0 {
		return AppConfig{}, fmt.Errorf("RAG_TOP_K must be > 0")
	}
	if cfg.DefaultMinScore < 0 || cfg.DefaultMinScore > 1 {
		return AppConfig{}, fmt.Errorf("RAG_MIN_SCORE must be between 0 and 1")
	}
	if cfg.ChunkSize <= 0 {
		return AppConfig{}, fmt.Errorf("RAG_CHUNK_SIZE must be > 0")
	}
	if cfg.ChunkOverlap < 0 {
		return AppConfig{}, fmt.Errorf("RAG_CHUNK_OVERLAP must be >= 0")
	}
	if cfg.ChunkOverlap >= cfg.ChunkSize {
		return AppConfig{}, fmt.Errorf("RAG_CHUNK_OVERLAP must be smaller than RAG_CHUNK_SIZE")
	}
	if cfg.RequestTimeout <= 0 {
		return AppConfig{}, fmt.Errorf("HTTP_TIMEOUT_SEC must be > 0")
	}

	return cfg, nil
}

func getEnv(key string, fallback string) string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	return raw
}

func getEnvInt(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	val, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return val, nil
}

func getEnvFloat(key string, fallback float64) (float64, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	val, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number: %w", key, err)
	}
	return val, nil
}
