package auth

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

// JWTMiddleware validates JWT tokens from Keycloak
type JWTMiddleware struct {
	keySetURL string
	issuer    string
	keySet    jwk.Set
	keySetMu  sync.RWMutex
	initOnce  sync.Once
}

// NewJWTMiddleware creates a new JWT middleware (lazy initialization)
func NewJWTMiddleware(issuerURL string) (*JWTMiddleware, error) {
	return &JWTMiddleware{
		keySetURL: issuerURL + "/protocol/openid-connect/certs",
		issuer:    issuerURL,
	}, nil
}

// ensureKeySet fetches JWKS if not already loaded (lazy initialization)
func (m *JWTMiddleware) ensureKeySet() error {
	var err error
	m.initOnce.Do(func() {
		keySet, fetchErr := jwk.Fetch(context.Background(), m.keySetURL)
		if fetchErr != nil {
			err = fmt.Errorf("failed to fetch JWKS: %w", fetchErr)
			return
		}
		m.keySetMu.Lock()
		m.keySet = keySet
		m.keySetMu.Unlock()
	})
	return err
}

// RequireRole creates a middleware that requires a specific role
func (m *JWTMiddleware) RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ensure JWKS is loaded (lazy initialization)
		if err := m.ensureKeySet(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Auth service unavailable: " + err.Error()})
			c.Abort()
			return
		}

		token, err := m.extractAndValidateToken(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: " + err.Error()})
			c.Abort()
			return
		}

		// Check role
		if !m.hasRole(token, role) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: missing role " + role})
			c.Abort()
			return
		}

		// Store token in context
		c.Set("token", token)
		c.Next()
	}
}

func (m *JWTMiddleware) extractAndValidateToken(c *gin.Context) (jwt.Token, error) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return nil, fmt.Errorf("missing Authorization header")
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil, fmt.Errorf("invalid Authorization header format")
	}

	tokenString := parts[1]

	// Get keySet (already ensured to be loaded by RequireRole)
	m.keySetMu.RLock()
	keySet := m.keySet
	m.keySetMu.RUnlock()

	// Parse and validate token
	token, err := jwt.Parse(
		[]byte(tokenString),
		jwt.WithKeySet(keySet),
		jwt.WithValidate(true),
		jwt.WithIssuer(m.issuer),
	)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	return token, nil
}

func (m *JWTMiddleware) hasRole(token jwt.Token, requiredRole string) bool {
	// Check realm roles
	if realmAccess, ok := token.Get("realm_access"); ok {
		if realmMap, ok := realmAccess.(map[string]interface{}); ok {
			if roles, ok := realmMap["roles"].([]interface{}); ok {
				for _, role := range roles {
					if roleStr, ok := role.(string); ok && roleStr == requiredRole {
						return true
					}
				}
			}
		}
	}

	// Also check direct realm_access.roles claim (array of strings)
	if roles, ok := token.Get("realm_access.roles"); ok {
		if rolesArray, ok := roles.([]interface{}); ok {
			for _, role := range rolesArray {
				if roleStr, ok := role.(string); ok && roleStr == requiredRole {
					return true
				}
			}
		}
	}

	return false
}

