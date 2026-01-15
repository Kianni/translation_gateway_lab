package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"translation-gateway/translator-api/internal/auth"
	"translation-gateway/translator-api/internal/config"
	"translation-gateway/translator-api/internal/engines"
	"translation-gateway/translator-api/internal/handlers"
	"translation-gateway/translator-api/internal/pipeline"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

type Server struct {
	config *config.Config
	router *gin.Engine
	server *http.Server
}

func New(cfg *config.Config) *Server {
	// Initialize engines
	nmtEngine := engines.NewNMTEngine(cfg.NMTServiceURL)

	var llmEngine engines.TranslationEngine
	if cfg.OpenAIAPIKey != "" {
		var err error
		llmEngine, err = engines.NewOpenAIEngine(cfg.OpenAIAPIKey, cfg.OpenAIModel)
		if err != nil {
			log.Printf("Warning: Failed to initialize OpenAI engine: %v", err)
		}
	}

	// Initialize translator
	translator := pipeline.NewTranslator(nmtEngine, llmEngine)

	// Initialize auth (JWT middleware uses lazy initialization - won't fail if Keycloak isn't ready yet)
	jwtMiddleware, err := auth.NewJWTMiddleware(cfg.KeycloakIssuerURL)
	if err != nil {
		log.Fatalf("Failed to create JWT middleware: %v", err)
	}

	oidcClient := auth.NewOIDCClient(
		cfg.KeycloakIssuerURL,
		cfg.KeycloakIssuerURLPublic,
		cfg.KeycloakClientUIID,
		"http://localhost:8080/ui/callback",
	)

	// Initialize handlers
	apiHandlers := handlers.NewAPIHandlers(translator)
	uiHandlers := handlers.NewUIHandlers(translator)

	// Setup router
	router := gin.Default()

	// Setup sessions with options to handle larger cookies if needed
	store := cookie.NewStore([]byte(cfg.SessionSecret))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400, // 24 hours
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
	})
	router.Use(sessions.Sessions("translation_session", store))

	// Load HTML templates
	router.LoadHTMLGlob("templates/*")

	// Static files
	router.Static("/static", "./static")

	// Routes
	router.GET("/", uiHandlers.Root)

	// UI routes
	ui := router.Group("/ui")
	{
		// Use OIDC login handler (redirects to Keycloak) instead of static login page
		ui.GET("/login", oidcClient.LoginHandler())
		ui.GET("/callback", oidcClient.CallbackHandler())
		ui.POST("/logout", oidcClient.LogoutHandler())
		ui.GET("/clear", oidcClient.ClearSessionHandler()) // Clear session for troubleshooting
		ui.GET("/playground", oidcClient.RequireAuth(), oidcClient.RequireRole("translator"), uiHandlers.Playground)
		ui.POST("/translate", oidcClient.RequireAuth(), oidcClient.RequireRole("translator"), uiHandlers.TranslateUI)
	}

	// API routes
	api := router.Group("/api")
	{
		api.GET("/health", apiHandlers.Health)
		api.POST("/translate", jwtMiddleware.RequireRole("translator"), apiHandlers.Translate)
		api.GET("/traces/:id", jwtMiddleware.RequireRole("translator"), apiHandlers.GetTrace)
	}

	return &Server{
		config: cfg,
		router: router,
		server: &http.Server{
			Addr:    ":" + cfg.Port,
			Handler: router,
		},
	}
}

func (s *Server) Start() error {
	log.Printf("Starting server on port %s", s.config.Port)

	// Start server in goroutine
	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}

	log.Println("Server exited")
	return nil
}
