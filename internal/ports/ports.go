package ports

import (
	"context"
	"mime/multipart"

	"missay_Go_rag/internal/model"
)

type FileStore interface {
	Save(ctx context.Context, fileHeader *multipart.FileHeader) (savedPath string, err error)
	Delete(ctx context.Context, path string) error
}

type DocumentRepository interface {
	Create(ctx context.Context, doc model.Document) error
	Update(ctx context.Context, doc model.Document) error
	GetByID(ctx context.Context, id string) (model.Document, error)
	List(ctx context.Context) ([]model.Document, error)
	Delete(ctx context.Context, id string) error
}

type DocumentJobRepository interface {
	Create(ctx context.Context, job model.DocumentJob) error
	Update(ctx context.Context, job model.DocumentJob) error
	GetByID(ctx context.Context, id string) (model.DocumentJob, error)
	GetByDocumentID(ctx context.Context, documentID string) (model.DocumentJob, error)
	ListPending(ctx context.Context, limit int) ([]model.DocumentJob, error)
	DeleteByDocumentID(ctx context.Context, documentID string) error
}

type UserRepository interface {
	Create(ctx context.Context, user model.User) error
	GetByID(ctx context.Context, id string) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	GetByUsername(ctx context.Context, username string) (model.User, error)
}

type Parser interface {
	Supports(ext string) bool
	Parse(ctx context.Context, filePath string) (model.ParseResult, error)
}

type Chunker interface {
	Split(ctx context.Context, doc model.Document, parsed model.ParseResult) ([]model.Chunk, error)
}

type Embedder interface {
	EmbedTexts(ctx context.Context, texts []string) ([][]float64, error)
}

type VectorStore interface {
	Upsert(ctx context.Context, chunks []model.EmbeddedChunk) error
	Search(ctx context.Context, query []float64, opt model.SearchOptions) ([]model.ScoredChunk, error)
	DeleteByDocumentID(ctx context.Context, documentID string) error
}

type PromptBuilder interface {
	BuildAnswerPrompt(question string, refs []model.ScoredChunk) (string, error)
}

type LLMClient interface {
	Generate(ctx context.Context, prompt string, opt model.GenerateOptions) (model.LLMResponse, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash string, password string) error
}

type TokenManager interface {
	IssueToken(user model.User) (string, error)
	ParseToken(token string) (model.AuthClaims, error)
}

type DocumentService interface {
	Ingest(ctx context.Context, fileHeader *multipart.FileHeader) (model.UploadResult, error)
	Get(ctx context.Context, documentID string) (model.Document, error)
	GetJob(ctx context.Context, documentID string) (model.DocumentJob, error)
	List(ctx context.Context) ([]model.Document, error)
	Delete(ctx context.Context, documentID string) error
}

type QAService interface {
	Ask(ctx context.Context, req model.AskRequest) (model.AskResponse, error)
}

type AuthService interface {
	Register(ctx context.Context, req model.RegisterRequest) (model.AuthResponse, error)
	Login(ctx context.Context, req model.LoginRequest) (model.AuthResponse, error)
	Me(ctx context.Context) (model.User, error)
}
