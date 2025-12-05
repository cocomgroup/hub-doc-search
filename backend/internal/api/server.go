package api

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"

	"hub-doc-search/backend/internal/db"
	"hub-doc-search/backend/internal/external"
	"hub-doc-search/backend/internal/services"
	"hub-doc-search/backend/internal/storage"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Server struct {
	router   *gin.Engine
	rag      *services.RAGService
	chat     *services.ChatService
	parser   *services.FileParser
	s3       *storage.S3Storage
	msGraph  *external.MSGraphClient
	database *db.Postgres
}

type ServerConfig struct {
	RAG      *services.RAGService
	Chat     *services.ChatService
	Parser   *services.FileParser
	S3       *storage.S3Storage
	MSGraph  *external.MSGraphClient
	Database *db.Postgres
}

func NewServer(rag *services.RAGService, chat *services.ChatService) *Server {
	return NewServerFull(&ServerConfig{
		RAG:    rag,
		Chat:   chat,
		Parser: services.NewFileParser(),
	})
}

func NewServerFull(cfg *ServerConfig) *Server {
	router := gin.Default()
	router.MaxMultipartMemory = 32 << 20

	router.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "HEAD"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Access-Token"},
		AllowCredentials: true,
	}))

	s := &Server{
		router:   router,
		rag:      cfg.RAG,
		chat:     cfg.Chat,
		parser:   cfg.Parser,
		s3:       cfg.S3,
		msGraph:  cfg.MSGraph,
		database: cfg.Database,
	}

	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	api := s.router.Group("/api")
	{
		api.GET("/health", s.health)
		api.HEAD("/health", s.health)

		// Documents
		api.POST("/documents", s.ingestDocument)
		api.POST("/documents/upload", s.uploadDocument)
		api.POST("/documents/url", s.ingestFromUrl)
		api.GET("/documents", s.listDocuments)
		api.GET("/documents/:id", s.getDocument)
		api.DELETE("/documents/:id", s.deleteDocument)
		api.GET("/documents/:id/chunks", s.getDocumentChunks)
		api.GET("/documents/:id/related", s.getRelatedDocuments)
		api.GET("/documents/:id/download", s.downloadDocument)

		// Collections
		api.POST("/collections", s.createCollection)
		api.GET("/collections", s.listCollections)
		api.GET("/collections/:id", s.getCollection)
		api.DELETE("/collections/:id", s.deleteCollection)
		api.GET("/collections/:id/documents", s.listCollectionDocuments)

		// Search & Chat
		api.POST("/search", s.searchDocuments)
		api.POST("/chat", s.chat_)

		// Microsoft Graph (OneDrive/SharePoint)
		if s.msGraph != nil {
			api.GET("/auth/microsoft", s.microsoftAuthURL)
			api.POST("/auth/microsoft/callback", s.microsoftCallback)
			api.GET("/external/onedrive/files", s.listOneDriveFiles)
			api.GET("/external/sharepoint/sites", s.listSharePointSites)
			api.GET("/external/sharepoint/files", s.listSharePointFiles)
			api.POST("/external/import", s.importExternalFile)
		}
	}
}

func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}

// ===== Types =====

type IngestRequest struct {
	Title        string                 `json:"title" binding:"required"`
	Content      string                 `json:"content" binding:"required"`
	Metadata     map[string]interface{} `json:"metadata"`
	CollectionID *string                `json:"collection_id,omitempty"`
}

type SearchRequest struct {
	Query        string  `json:"query" binding:"required"`
	Limit        int     `json:"limit"`
	Threshold    float64 `json:"threshold"`
	CollectionID *string `json:"collection_id,omitempty"`
}

type CollectionRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Metadata    map[string]interface{} `json:"metadata"`
}

type ImportRequest struct {
	Source       string  `json:"source" binding:"required"`
	ItemID       string  `json:"item_id" binding:"required"`
	SiteID       string  `json:"site_id,omitempty"`
	AccessToken  string  `json:"access_token" binding:"required"`
	CollectionID *string `json:"collection_id,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// ===== Health =====

func (s *Server) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// ===== Documents =====

func (s *Server) ingestDocument(c *gin.Context) {
	var req IngestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	doc, err := s.rag.IngestDocument(c.Request.Context(), req.Title, req.Content, req.Metadata)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, doc)
}

func (s *Server) uploadDocument(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "file is required"})
		return
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Parse file
	if s.parser == nil {
		s.parser = services.NewFileParser()
	}
	parseResult, err := s.parser.Parse(c.Request.Context(), header.Filename, contentType, file)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: fmt.Sprintf("failed to parse file: %v", err)})
		return
	}

	// Upload to S3 if configured
	var s3Key, s3Bucket *string
	if s.s3 != nil {
		file.Seek(0, io.SeekStart)
		stored, err := s.s3.Upload(c.Request.Context(), header.Filename, contentType, file)
		if err == nil {
			s3Key = &stored.Key
			bucket := "documents"
			s3Bucket = &bucket
		}
	}

	metadata := map[string]interface{}{
		"filename":     header.Filename,
		"content_type": contentType,
		"file_size":    header.Size,
		"word_count":   parseResult.WordCount,
	}

	// Use database directly if available, otherwise use RAG service
	if s.database != nil {
		doc := &db.Document{
			Title:       parseResult.Title,
			Content:     parseResult.Content,
			Metadata:    metadata,
			S3Key:       s3Key,
			S3Bucket:    s3Bucket,
			SourceType:  "upload",
			ContentType: &contentType,
			FileSize:    &header.Size,
		}
		doc, err = s.database.CreateDocumentFull(c.Request.Context(), doc)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusCreated, doc)
	} else {
		doc, err := s.rag.IngestDocument(c.Request.Context(), parseResult.Title, parseResult.Content, metadata)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusCreated, doc)
	}
}

func (s *Server) ingestFromUrl(c *gin.Context) {
	var req struct {
		URL          string  `json:"url" binding:"required"`
		CollectionID *string `json:"collection_id,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	// Fetch the URL content
	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Get(req.URL)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: fmt.Sprintf("failed to fetch URL: %v", err)})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: fmt.Sprintf("URL returned status %d", resp.StatusCode)})
		return
	}

	// Determine content type and filename
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "text/html"
	}

	// Extract filename from URL
	filename := filepath.Base(req.URL)
	if filename == "" || filename == "." || filename == "/" {
		filename = "document"
	}

	// Parse the content
	if s.parser == nil {
		s.parser = services.NewFileParser()
	}
	parseResult, err := s.parser.Parse(c.Request.Context(), filename, contentType, resp.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: fmt.Sprintf("failed to parse content: %v", err)})
		return
	}

	// Use URL as title if parsing didn't extract one
	if parseResult.Title == "" || parseResult.Title == filename {
		parseResult.Title = req.URL
	}

	metadata := map[string]interface{}{
		"source_url":   req.URL,
		"content_type": contentType,
		"word_count":   parseResult.WordCount,
	}

	sourceURL := req.URL

	// Create document
	if s.database != nil {
		var collectionID *uuid.UUID
		if req.CollectionID != nil {
			id, err := uuid.Parse(*req.CollectionID)
			if err != nil {
				c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid collection_id"})
				return
			}
			collectionID = &id
		}

		doc := &db.Document{
			Title:        parseResult.Title,
			Content:      parseResult.Content,
			Metadata:     metadata,
			SourceType:   "url",
			SourceURL:    &sourceURL,
			ContentType:  &contentType,
			CollectionID: collectionID,
		}
		doc, err = s.database.CreateDocumentFull(c.Request.Context(), doc)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusCreated, doc)
	} else {
		doc, err := s.rag.IngestDocument(c.Request.Context(), parseResult.Title, parseResult.Content, metadata)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusCreated, doc)
	}
}

func (s *Server) listDocuments(c *gin.Context) {
	limit, offset := 20, 0
	if l := c.Query("limit"); l != "" {
		if p, err := parseInt(l); err == nil {
			limit = p
		}
	}
	if o := c.Query("offset"); o != "" {
		if p, err := parseInt(o); err == nil {
			offset = p
		}
	}

	docs, err := s.rag.ListDocuments(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, docs)
}

func (s *Server) getDocument(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid document ID"})
		return
	}

	doc, err := s.rag.GetDocument(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	if doc == nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "document not found"})
		return
	}
	c.JSON(http.StatusOK, doc)
}

func (s *Server) deleteDocument(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid document ID"})
		return
	}

	if err := s.rag.DeleteDocument(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) getDocumentChunks(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid document ID"})
		return
	}

	chunks, err := s.rag.GetDocumentChunks(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, chunks)
}

func (s *Server) getRelatedDocuments(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid document ID"})
		return
	}

	if s.database == nil {
		c.JSON(http.StatusNotImplemented, ErrorResponse{Error: "related documents not available"})
		return
	}

	docs, err := s.database.GetRelatedDocuments(c.Request.Context(), id, c.Query("type"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, docs)
}

func (s *Server) downloadDocument(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid document ID"})
		return
	}

	if s.s3 == nil || s.database == nil {
		c.JSON(http.StatusNotImplemented, ErrorResponse{Error: "download not available"})
		return
	}

	doc, err := s.rag.GetDocument(c.Request.Context(), id)
	if err != nil || doc == nil || doc.S3Key == nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "file not available"})
		return
	}

	url, err := s.s3.GetPresignedURL(c.Request.Context(), *doc.S3Key, 15*time.Minute)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"download_url": url})
}

// ===== Collections =====

func (s *Server) createCollection(c *gin.Context) {
	if s.database == nil {
		c.JSON(http.StatusNotImplemented, ErrorResponse{Error: "collections not available"})
		return
	}

	var req CollectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	col, err := s.database.CreateCollection(c.Request.Context(), req.Name, req.Description, req.Metadata)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, col)
}

func (s *Server) listCollections(c *gin.Context) {
	if s.database == nil {
		c.JSON(http.StatusOK, []interface{}{})
		return
	}

	cols, err := s.database.ListCollections(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, cols)
}

func (s *Server) getCollection(c *gin.Context) {
	if s.database == nil {
		c.JSON(http.StatusNotImplemented, ErrorResponse{Error: "collections not available"})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid collection ID"})
		return
	}

	col, err := s.database.GetCollection(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	if col == nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "collection not found"})
		return
	}
	c.JSON(http.StatusOK, col)
}

func (s *Server) deleteCollection(c *gin.Context) {
	if s.database == nil {
		c.JSON(http.StatusNotImplemented, ErrorResponse{Error: "collections not available"})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid collection ID"})
		return
	}

	if err := s.database.DeleteCollection(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) listCollectionDocuments(c *gin.Context) {
	if s.database == nil {
		c.JSON(http.StatusOK, []interface{}{})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid collection ID"})
		return
	}

	docs, err := s.database.ListDocumentsByCollection(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, docs)
}

// ===== Search =====

func (s *Server) searchDocuments(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 5
	}
	threshold := req.Threshold
	if threshold <= 0 {
		threshold = 0.7
	}

	results, err := s.rag.Search(c.Request.Context(), req.Query, limit, threshold)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, results)
}

// ===== Chat =====

func (s *Server) chat_(c *gin.Context) {
	var req services.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	resp, err := s.chat.Chat(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// ===== Microsoft Graph =====

func (s *Server) microsoftAuthURL(c *gin.Context) {
	redirectURI := c.Query("redirect_uri")
	if redirectURI == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "redirect_uri required"})
		return
	}

	state := uuid.New().String()
	c.JSON(http.StatusOK, gin.H{
		"auth_url": s.msGraph.GetAuthURL(redirectURI, state),
		"state":    state,
	})
}

func (s *Server) microsoftCallback(c *gin.Context) {
	var req struct {
		Code        string `json:"code" binding:"required"`
		RedirectURI string `json:"redirect_uri" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	token, err := s.msGraph.GetUserToken(c.Request.Context(), req.Code, req.RedirectURI)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": token.AccessToken, "expires_in": token.ExpiresIn})
}

func (s *Server) listOneDriveFiles(c *gin.Context) {
	token := c.GetHeader("X-Access-Token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "access token required"})
		return
	}

	files, err := s.msGraph.ListOneDriveFiles(c.Request.Context(), token, c.Query("path"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, files)
}

func (s *Server) listSharePointSites(c *gin.Context) {
	token := c.GetHeader("X-Access-Token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "access token required"})
		return
	}

	sites, err := s.msGraph.ListSharePointSites(c.Request.Context(), token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, sites)
}

func (s *Server) listSharePointFiles(c *gin.Context) {
	token := c.GetHeader("X-Access-Token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "access token required"})
		return
	}

	siteID := c.Query("site_id")
	if siteID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "site_id required"})
		return
	}

	files, err := s.msGraph.ListSharePointFiles(c.Request.Context(), token, siteID, c.Query("path"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, files)
}

func (s *Server) importExternalFile(c *gin.Context) {
	var req ImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	var content io.ReadCloser
	var contentType, filename string
	var err error

	switch req.Source {
	case "onedrive":
		content, contentType, err = s.msGraph.DownloadFile(c.Request.Context(), req.AccessToken, req.ItemID)
		filename = req.ItemID
	case "sharepoint":
		if req.SiteID == "" {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "site_id required for SharePoint"})
			return
		}
		content, contentType, err = s.msGraph.DownloadSharePointFile(c.Request.Context(), req.AccessToken, req.SiteID, req.ItemID)
		filename = req.ItemID
	default:
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid source"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	defer content.Close()

	parseResult, err := s.parser.Parse(c.Request.Context(), filename, contentType, content)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	metadata := map[string]interface{}{
		"source":       req.Source,
		"item_id":      req.ItemID,
		"content_type": contentType,
	}

	doc, err := s.rag.IngestDocument(c.Request.Context(), parseResult.Title, parseResult.Content, metadata)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, doc)
}

// ===== Utilities =====

func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

func getFilenameFromPath(p string) string {
	return filepath.Base(p)
}