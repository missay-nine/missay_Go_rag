package model

import "time"

type DocumentStatus string

const (
	DocumentPending DocumentStatus = "pending"
	DocumentReady   DocumentStatus = "ready"
	DocumentFailed  DocumentStatus = "failed"
)

type DocumentJobStatus string

const (
	DocumentJobQueued     DocumentJobStatus = "queued"
	DocumentJobProcessing DocumentJobStatus = "processing"
	DocumentJobCompleted  DocumentJobStatus = "completed"
	DocumentJobFailed     DocumentJobStatus = "failed"
)

type Document struct {
	ID         string         `json:"id"`
	UserID     string         `json:"userId,omitempty"`
	FileName   string         `json:"fileName"`
	FileType   string         `json:"fileType"`
	FilePath   string         `json:"filePath,omitempty"`
	Title      string         `json:"title"`
	Status     DocumentStatus `json:"status"`
	ChunkCount int            `json:"chunkCount"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
	ErrorMsg   string         `json:"errorMsg,omitempty"`
}

type DocumentJob struct {
	ID         string            `json:"id"`
	DocumentID string            `json:"documentId"`
	Status     DocumentJobStatus `json:"status"`
	RetryCount int               `json:"retryCount"`
	ErrorMsg   string            `json:"errorMsg,omitempty"`
	StartedAt  *time.Time        `json:"startedAt,omitempty"`
	FinishedAt *time.Time        `json:"finishedAt,omitempty"`
	CreatedAt  time.Time         `json:"createdAt"`
	UpdatedAt  time.Time         `json:"updatedAt"`
}

type Section struct {
	Title   string
	Level   int
	Order   int
	Content string
}

type ParseResult struct {
	Title     string
	PlainText string
	Sections  []Section
}

type Chunk struct {
	ID           string
	DocumentID   string
	DocumentName string
	Index        int
	Title        string
	Content      string
	TokenCount   int
	StartOffset  int
	EndOffset    int
	CreatedAt    time.Time
}

type EmbeddedChunk struct {
	Chunk  Chunk
	Vector []float64
}

type ScoredChunk struct {
	Chunk  Chunk
	Score  float64
	Vector []float64
}

type AskRequest struct {
	Question string `json:"question"`
	TopK     int    `json:"top_k,omitempty"`
}

type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type AuthClaims struct {
	UserID    string
	Username  string
	Email     string
	ExpiresAt time.Time
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type SourceItem struct {
	DocumentID   string  `json:"document_id"`
	DocumentName string  `json:"document"`
	ChunkID      string  `json:"chunk_id"`
	ChunkIndex   int     `json:"chunk_index"`
	ChunkText    string  `json:"chunk"`
	Score        float64 `json:"score"`
}

type AskResponse struct {
	Answer  string       `json:"answer"`
	Sources []SourceItem `json:"sources"`
}

type UploadResult struct {
	Document Document
	Job      DocumentJob
	Chunks   []Chunk
}

type SearchOptions struct {
	TopK        int
	MinScore    float64
	DocumentIDs []string
}

type GenerateOptions struct {
	Model       string
	Temperature float64
	MaxTokens   int
}

type LLMResponse struct {
	Text      string
	Model     string
	TokenUsed int
}
