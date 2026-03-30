package main

import (
	"context"
	"log"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"missay_Go_rag/config"
	"missay_Go_rag/internal/document"
	"missay_Go_rag/internal/handler"
	"missay_Go_rag/internal/middleware"
	"missay_Go_rag/internal/ports"
	"missay_Go_rag/internal/rag"
	"missay_Go_rag/internal/security"
	"missay_Go_rag/internal/service"
	"missay_Go_rag/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	vectorPath := filepath.Join(cfg.DataDir, "metadata", "vectors.json")
	jobPath := filepath.Join(cfg.DataDir, "metadata", "document_jobs.json")
	vectorStore, err := store.NewLocalVectorStore(vectorPath)
	if err != nil {
		log.Fatalf("init vector store failed: %v", err)
	}

	var docRepo ports.DocumentRepository = store.NewJSONDocumentRepository(cfg.MetadataPath)
	var jobRepo ports.DocumentJobRepository = store.NewJSONDocumentJobRepository(jobPath)
	var userRepo ports.UserRepository
	if cfg.DBDSN != "" {
		db, err := store.OpenMySQL(cfg.DBDSN, cfg.DBMaxOpenConns, cfg.DBMaxIdleConns, cfg.DBConnMaxLife)
		if err != nil {
			log.Fatalf("init mysql failed: %v", err)
		}
		defer db.Close()

		if cfg.DBAutoMigrate {
			if err := store.EnsureMySQLSchema(context.Background(), db); err != nil {
				log.Fatalf("auto migrate mysql schema failed: %v", err)
			}
		}

		docRepo = store.NewMySQLDocumentRepository(db)
		jobRepo = store.NewMySQLDocumentJobRepository(db)
		userRepo = store.NewMySQLUserRepository(db)
	}

	docService := &service.DocumentAppService{
		FileStore: store.NewLocalFileStore(cfg.DocsDir),
		Repo:      docRepo,
		JobRepo:   jobRepo,
		Parser:    document.NewParser(),
		Chunker:   rag.NewChunker(cfg.ChunkSize, cfg.ChunkOverlap),
		Embedder:  rag.NewDashScopeEmbedder(cfg.DashScopeAPIKey, cfg.DashScopeBaseURL, cfg.EmbeddingModel, cfg.RequestTimeout),
		VectorDB:  vectorStore,
	}

	qaService := &service.QAAppService{
		Repo:            docRepo,
		Embedder:        rag.NewDashScopeEmbedder(cfg.DashScopeAPIKey, cfg.DashScopeBaseURL, cfg.EmbeddingModel, cfg.RequestTimeout),
		VectorDB:        vectorStore,
		PromptBuilder:   rag.NewPromptBuilder(),
		LLM:             rag.NewDashScopeLLM(cfg.DashScopeAPIKey, cfg.DashScopeBaseURL, cfg.ChatModel, cfg.RequestTimeout),
		DefaultTopK:     cfg.DefaultTopK,
		DefaultMinScore: cfg.DefaultMinScore,
	}

	go startDocumentWorker(docService)

	documentHandler := handler.NewDocumentHandler(docService)
	qaHandler := handler.NewQAHandler(qaService)
	var authHandler *handler.AuthHandler
	var authMiddleware gin.HandlerFunc
	if cfg.AuthEnabled {
		if userRepo == nil {
			log.Fatalf("auth is enabled but user repository is not configured")
		}

		tokenManager := security.NewJWTTokenManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTTTL)
		authMiddleware = middleware.RequireAuth(tokenManager)
		authHandler = handler.NewAuthHandler(&service.AuthAppService{
			Users:        userRepo,
			PasswordHash: security.NewBcryptPasswordHasher(0),
			Tokens:       tokenManager,
		})
	}

	router := gin.Default()
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.StaticFile("/", filepath.Join("web", "index.html"))

	api := router.Group("/api")
	{
		if cfg.AuthEnabled {
			api.POST("/auth/register", authHandler.Register)
			api.POST("/auth/login", authHandler.Login)

			protected := api.Group("/")
			protected.Use(authMiddleware)
			protected.GET("/auth/me", authHandler.Me)
			protected.POST("/documents/upload", documentHandler.Upload)
			protected.GET("/documents", documentHandler.List)
			protected.GET("/documents/:id", documentHandler.Get)
			protected.GET("/documents/:id/job", documentHandler.GetJob)
			protected.DELETE("/documents/:id", documentHandler.Delete)
			protected.POST("/ask", qaHandler.Ask)
		} else {
			api.POST("/documents/upload", documentHandler.Upload)
			api.GET("/documents", documentHandler.List)
			api.GET("/documents/:id", documentHandler.Get)
			api.GET("/documents/:id/job", documentHandler.GetJob)
			api.DELETE("/documents/:id", documentHandler.Delete)
			api.POST("/ask", qaHandler.Ask)
		}
	}

	addr := ":" + cfg.HTTPPort
	log.Printf("server listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("server stopped with error: %v", err)
	}
}

func startDocumentWorker(docService *service.DocumentAppService) {
	if docService == nil {
		return
	}

	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()

	for {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		if err := docService.ProcessPendingJobs(ctx, 5); err != nil {
			log.Printf("document worker error: %v", err)
		}
		cancel()
		<-ticker.C
	}
}
