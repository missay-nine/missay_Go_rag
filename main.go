package main

import (
	"log"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"missay_Go_rag/config"
	"missay_Go_rag/internal/document"
	"missay_Go_rag/internal/handler"
	"missay_Go_rag/internal/rag"
	"missay_Go_rag/internal/service"
	"missay_Go_rag/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	vectorPath := filepath.Join(cfg.DataDir, "metadata", "vectors.json")
	vectorStore, err := store.NewLocalVectorStore(vectorPath)
	if err != nil {
		log.Fatalf("init vector store failed: %v", err)
	}

	docService := &service.DocumentAppService{
		FileStore: store.NewLocalFileStore(cfg.DocsDir),
		Repo:      store.NewJSONDocumentRepository(cfg.MetadataPath),
		Parser:    document.NewParser(),
		Chunker:   rag.NewChunker(cfg.ChunkSize, cfg.ChunkOverlap),
		Embedder:  rag.NewDashScopeEmbedder(cfg.DashScopeAPIKey, cfg.DashScopeBaseURL, cfg.EmbeddingModel, cfg.RequestTimeout),
		VectorDB:  vectorStore,
	}

	qaService := &service.QAAppService{
		Embedder:        rag.NewDashScopeEmbedder(cfg.DashScopeAPIKey, cfg.DashScopeBaseURL, cfg.EmbeddingModel, cfg.RequestTimeout),
		VectorDB:        vectorStore,
		PromptBuilder:   rag.NewPromptBuilder(),
		LLM:             rag.NewDashScopeLLM(cfg.DashScopeAPIKey, cfg.DashScopeBaseURL, cfg.ChatModel, cfg.RequestTimeout),
		DefaultTopK:     cfg.DefaultTopK,
		DefaultMinScore: cfg.DefaultMinScore,
	}

	documentHandler := handler.NewDocumentHandler(docService)
	qaHandler := handler.NewQAHandler(qaService)

	router := gin.Default()
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.StaticFile("/", filepath.Join("web", "index.html"))

	api := router.Group("/api")
	{
		api.POST("/documents/upload", documentHandler.Upload)
		api.GET("/documents", documentHandler.List)
		api.DELETE("/documents/:id", documentHandler.Delete)
		api.POST("/ask", qaHandler.Ask)
	}

	addr := ":" + cfg.HTTPPort
	log.Printf("server listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("server stopped with error: %v", err)
	}
}
