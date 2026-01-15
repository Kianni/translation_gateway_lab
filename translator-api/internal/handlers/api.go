package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"translation-gateway/translator-api/internal/models"
	"translation-gateway/translator-api/internal/pipeline"
)

// APIHandlers handles API endpoints
type APIHandlers struct {
	translator *pipeline.Translator
}

// NewAPIHandlers creates new API handlers
func NewAPIHandlers(translator *pipeline.Translator) *APIHandlers {
	return &APIHandlers{
		translator: translator,
	}
}

// Health returns health status
func (h *APIHandlers) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}

// Translate handles translation requests
func (h *APIHandlers) Translate(c *gin.Context) {
	var req models.TranslationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate engine
	if req.Engine == "" {
		req.Engine = "auto"
	}
	if req.Engine != "nmt" && req.Engine != "llm" && req.Engine != "auto" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid engine: must be nmt, llm, or auto"})
		return
	}

	response, trace, err := h.translator.Translate(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
	_ = trace // Trace is stored internally
}

// GetTrace retrieves a trace by ID
func (h *APIHandlers) GetTrace(c *gin.Context) {
	traceID := c.Param("id")
	trace, ok := h.translator.GetTrace(traceID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "trace not found"})
		return
	}

	c.JSON(http.StatusOK, trace)
}

