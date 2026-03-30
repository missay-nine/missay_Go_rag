package config

import (
	"testing"
	"time"
)

func clearEnv(t *testing.T) {
	t.Helper()

	keys := []string{
		"APP_HTTP_PORT",
		"APP_AUTH_ENABLED",
		"APP_JWT_SECRET",
		"APP_JWT_ISSUER",
		"APP_JWT_TTL_HOURS",
		"DASHSCOPE_API_KEY",
		"DASHSCOPE_BASE_URL",
		"DASHSCOPE_EMBEDDING_MODEL",
		"DASHSCOPE_CHAT_MODEL",
		"DATA_DIR",
		"DATA_DOCS_DIR",
		"DATA_METADATA_PATH",
		"DB_DRIVER",
		"DB_DSN",
		"DB_AUTO_MIGRATE",
		"DB_MAX_OPEN_CONNS",
		"DB_MAX_IDLE_CONNS",
		"DB_CONN_MAX_LIFETIME_MIN",
		"RAG_TOP_K",
		"RAG_MIN_SCORE",
		"RAG_CHUNK_SIZE",
		"RAG_CHUNK_OVERLAP",
		"HTTP_TIMEOUT_SEC",
	}

	for _, k := range keys {
		t.Setenv(k, "")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)
	t.Setenv("DASHSCOPE_API_KEY", "key-123")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.HTTPPort != "8080" {
		t.Fatalf("HTTPPort = %q, want %q", cfg.HTTPPort, "8080")
	}
	if cfg.AuthEnabled {
		t.Fatal("AuthEnabled = true, want false")
	}
	if cfg.EmbeddingModel != "text-embedding-v3" {
		t.Fatalf("EmbeddingModel = %q", cfg.EmbeddingModel)
	}
	if cfg.ChatModel != "qwen-plus" {
		t.Fatalf("ChatModel = %q", cfg.ChatModel)
	}
	if cfg.DataDir != "data" {
		t.Fatalf("DataDir = %q", cfg.DataDir)
	}
	if cfg.DocsDir != "data\\docs" {
		t.Fatalf("DocsDir = %q", cfg.DocsDir)
	}
	if cfg.MetadataPath != "data\\metadata\\documents.json" {
		t.Fatalf("MetadataPath = %q", cfg.MetadataPath)
	}
	if cfg.DefaultTopK != 5 {
		t.Fatalf("DefaultTopK = %d", cfg.DefaultTopK)
	}
	if cfg.DefaultMinScore != 0.15 {
		t.Fatalf("DefaultMinScore = %v", cfg.DefaultMinScore)
	}
	if cfg.ChunkSize != 300 {
		t.Fatalf("ChunkSize = %d", cfg.ChunkSize)
	}
	if cfg.ChunkOverlap != 50 {
		t.Fatalf("ChunkOverlap = %d", cfg.ChunkOverlap)
	}
	if cfg.RequestTimeout != 30*time.Second {
		t.Fatalf("RequestTimeout = %s", cfg.RequestTimeout)
	}
	if cfg.JWTTTL != 72*time.Hour {
		t.Fatalf("JWTTTL = %s", cfg.JWTTTL)
	}
	if cfg.DBDriver != "mysql" {
		t.Fatalf("DBDriver = %q", cfg.DBDriver)
	}
}

func TestLoadOverrides(t *testing.T) {
	clearEnv(t)
	t.Setenv("APP_HTTP_PORT", "9090")
	t.Setenv("APP_AUTH_ENABLED", "true")
	t.Setenv("APP_JWT_SECRET", "jwt-secret")
	t.Setenv("APP_JWT_ISSUER", "issuer-test")
	t.Setenv("APP_JWT_TTL_HOURS", "24")
	t.Setenv("DASHSCOPE_API_KEY", "key-abc")
	t.Setenv("DASHSCOPE_EMBEDDING_MODEL", "text-embedding-test")
	t.Setenv("DASHSCOPE_CHAT_MODEL", "qwen-test")
	t.Setenv("DATA_DIR", "var/data")
	t.Setenv("DATA_DOCS_DIR", "var/docs")
	t.Setenv("DATA_METADATA_PATH", "var/meta/documents.json")
	t.Setenv("DB_DRIVER", "mysql")
	t.Setenv("DB_DSN", "user:pass@tcp(localhost:3306)/gorag")
	t.Setenv("DB_AUTO_MIGRATE", "false")
	t.Setenv("DB_MAX_OPEN_CONNS", "20")
	t.Setenv("DB_MAX_IDLE_CONNS", "8")
	t.Setenv("DB_CONN_MAX_LIFETIME_MIN", "45")
	t.Setenv("RAG_TOP_K", "8")
	t.Setenv("RAG_MIN_SCORE", "0.35")
	t.Setenv("RAG_CHUNK_SIZE", "420")
	t.Setenv("RAG_CHUNK_OVERLAP", "60")
	t.Setenv("HTTP_TIMEOUT_SEC", "45")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.HTTPPort != "9090" || cfg.EmbeddingModel != "text-embedding-test" || cfg.ChatModel != "qwen-test" {
		t.Fatalf("override did not apply: %+v", cfg)
	}
	if !cfg.AuthEnabled || cfg.JWTSecret != "jwt-secret" || cfg.JWTIssuer != "issuer-test" || cfg.JWTTTL != 24*time.Hour {
		t.Fatalf("auth override did not apply: %+v", cfg)
	}
	if cfg.DocsDir != "var/docs" || cfg.MetadataPath != "var/meta/documents.json" {
		t.Fatalf("path override did not apply: %+v", cfg)
	}
	if cfg.DBDSN != "user:pass@tcp(localhost:3306)/gorag" || cfg.DBAutoMigrate || cfg.DBMaxOpenConns != 20 || cfg.DBMaxIdleConns != 8 || cfg.DBConnMaxLife != 45*time.Minute {
		t.Fatalf("db override did not apply: %+v", cfg)
	}
	if cfg.DefaultTopK != 8 || cfg.DefaultMinScore != 0.35 || cfg.ChunkSize != 420 || cfg.ChunkOverlap != 60 {
		t.Fatalf("rag override did not apply: %+v", cfg)
	}
	if cfg.RequestTimeout != 45*time.Second {
		t.Fatalf("timeout override did not apply: %s", cfg.RequestTimeout)
	}
}

func TestLoadMissingAPIKey(t *testing.T) {
	clearEnv(t)

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected error for missing api key, got nil")
	}
}

func TestLoadInvalidInt(t *testing.T) {
	clearEnv(t)
	t.Setenv("DASHSCOPE_API_KEY", "key-123")
	t.Setenv("RAG_TOP_K", "abc")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected integer parse error, got nil")
	}
}

func TestLoadInvalidOverlap(t *testing.T) {
	clearEnv(t)
	t.Setenv("DASHSCOPE_API_KEY", "key-123")
	t.Setenv("RAG_CHUNK_SIZE", "100")
	t.Setenv("RAG_CHUNK_OVERLAP", "100")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected overlap validation error, got nil")
	}
}

func TestLoadInvalidMinScore(t *testing.T) {
	clearEnv(t)
	t.Setenv("DASHSCOPE_API_KEY", "key-123")
	t.Setenv("RAG_MIN_SCORE", "1.5")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected min score validation error, got nil")
	}
}

func TestLoadAuthEnabledRequiresJWTSecret(t *testing.T) {
	clearEnv(t)
	t.Setenv("DASHSCOPE_API_KEY", "key-123")
	t.Setenv("APP_AUTH_ENABLED", "true")
	t.Setenv("DB_DSN", "user:pass@tcp(localhost:3306)/gorag")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected jwt secret validation error, got nil")
	}
}
