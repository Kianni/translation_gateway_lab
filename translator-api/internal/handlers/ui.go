package handlers

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"translation-gateway/translator-api/internal/models"
	"translation-gateway/translator-api/internal/pipeline"
)

// UIHandlers handles UI endpoints
type UIHandlers struct {
	translator *pipeline.Translator
}

// NewUIHandlers creates new UI handlers
func NewUIHandlers(translator *pipeline.Translator) *UIHandlers {
	return &UIHandlers{
		translator: translator,
	}
}

// Root redirects to playground or login
func (h *UIHandlers) Root(c *gin.Context) {
	session := sessions.Default(c)
	if session.Get("user_logged_in") == true {
		c.Redirect(http.StatusFound, "/ui/playground")
	} else {
		c.Redirect(http.StatusFound, "/ui/login")
	}
}

// Login renders login page
func (h *UIHandlers) Login(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Login",
	})
}

// Playground renders the main playground page
func (h *UIHandlers) Playground(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("username")
	if username == nil {
		username = "User"
	}

	c.HTML(http.StatusOK, "playground.html", gin.H{
		"title":    "Translation Playground",
		"username": username,
	})
}

// TranslateUI handles HTMX translation requests
func (h *UIHandlers) TranslateUI(c *gin.Context) {
	var req models.TranslationRequest
	
	// Parse form data
	req.Text = c.PostForm("text")
	if req.Text == "" {
		c.HTML(http.StatusBadRequest, "translation_result.html", gin.H{
			"error": "text is required",
		})
		return
	}
	
	req.SourceLang = c.PostForm("source_lang")
	req.TargetLang = c.PostForm("target_lang")
	req.Engine = c.PostForm("engine")
	if req.Engine == "" {
		req.Engine = "auto"
	}
	
	// Validate engine
	if req.Engine != "nmt" && req.Engine != "llm" && req.Engine != "auto" {
		c.HTML(http.StatusBadRequest, "translation_result.html", gin.H{
			"error": "invalid engine: must be nmt, llm, or auto",
		})
		return
	}
	
	// Parse glossary from form
	req.Glossary = make(map[string]string)
	terms := c.PostFormArray("glossary_term[]")
	translations := c.PostFormArray("glossary_translation[]")
	for i, term := range terms {
		if i < len(translations) && term != "" && translations[i] != "" {
			req.Glossary[term] = translations[i]
		}
	}
	
	req.Options.PreserveHTML = c.PostForm("preserve_html") == "true"
	req.Options.RetryOnFail = c.PostForm("retry_on_fail") == "true"

	response, trace, err := h.translator.Translate(c.Request.Context(), req)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "translation_result.html", gin.H{
			"error": err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "translation_result.html", gin.H{
		"response": response,
		"trace":    trace,
	})
}
