package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

// OIDCClient handles OIDC authentication flow
type OIDCClient struct {
	config        *oauth2.Config
	issuerURL     string
	issuerURLPublic string
}

// NewOIDCClient creates a new OIDC client
func NewOIDCClient(issuerURL, issuerURLPublic, clientID, redirectURI string) *OIDCClient {
	// Use public URL for browser redirects, internal URL for token exchange
	return &OIDCClient{
		config: &oauth2.Config{
			ClientID:    clientID,
			RedirectURL: redirectURI,
			Scopes:      []string{"openid", "profile", "email"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  issuerURLPublic + "/protocol/openid-connect/auth",
				TokenURL: issuerURL + "/protocol/openid-connect/token",
			},
		},
		issuerURL:     issuerURL,
		issuerURLPublic: issuerURLPublic,
	}
}

// LoginHandler initiates the OIDC login flow with PKCE
func (c *OIDCClient) LoginHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		session := sessions.Default(ctx)

		// Clear any existing session data before starting new login
		// This prevents issues with corrupted or oversized sessions
		session.Clear()

		// Generate PKCE verifier and challenge
		verifier := generatePKCEVerifier()
		challenge := generatePKCEChallenge(verifier)

		// Store verifier in session
		session.Set("pkce_verifier", verifier)
		session.Set("oauth_state", generateState())
		if err := session.Save(); err != nil {
			log.Printf("OIDC login error: Failed to save session: %v", err)
			// Clear session on error
			session.Clear()
			session.Save()
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save session"})
			return
		}

		// Build authorization URL with PKCE
		authURL := c.config.AuthCodeURL(
			session.Get("oauth_state").(string),
			oauth2.SetAuthURLParam("code_challenge", challenge),
			oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		)

		ctx.Redirect(http.StatusFound, authURL)
	}
}

// CallbackHandler handles the OIDC callback
func (c *OIDCClient) CallbackHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		session := sessions.Default(ctx)

		// Verify state
		state := ctx.Query("state")
		savedState := session.Get("oauth_state")
		if savedState == nil || state != savedState.(string) {
			log.Printf("OIDC callback error: Invalid state parameter (got: %s, expected: %v)", state, savedState)
			// Clear session on error to prevent corrupted state
			session.Clear()
			session.Save()
			ctx.Redirect(http.StatusFound, "/ui/login?error=invalid_state")
			return
		}

		// Get authorization code
		code := ctx.Query("code")
		if code == "" {
			log.Printf("OIDC callback error: Missing authorization code")
			// Clear session on error to prevent corrupted state
			session.Clear()
			session.Save()
			ctx.Redirect(http.StatusFound, "/ui/login?error=missing_code")
			return
		}

		// Get PKCE verifier
		verifier := session.Get("pkce_verifier")
		if verifier == nil {
			log.Printf("OIDC callback error: Missing PKCE verifier")
			// Clear session on error to prevent corrupted state
			session.Clear()
			session.Save()
			ctx.Redirect(http.StatusFound, "/ui/login?error=missing_verifier")
			return
		}

		// Exchange code for token
		token, err := c.config.Exchange(
			context.Background(),
			code,
			oauth2.SetAuthURLParam("code_verifier", verifier.(string)),
		)
		if err != nil {
			log.Printf("OIDC callback error: Failed to exchange token: %v", err)
			// Clear session on error to prevent corrupted state
			session.Clear()
			session.Save()
			ctx.Redirect(http.StatusFound, "/ui/login?error=token_exchange_failed")
			return
		}

		// Store only essential info in session (not full token JSON to avoid cookie size limits)
		// Don't store refresh token to reduce cookie size - we can re-authenticate if needed
		// Store just the access token string, not the full JSON
		session.Set("access_token", token.AccessToken)
		// Skip refresh token to reduce cookie size - browsers have ~4KB cookie limit
		// if token.RefreshToken != "" {
		// 	session.Set("refresh_token", token.RefreshToken)
		// }
		session.Set("user_logged_in", true)

		// Parse token to extract roles and username
		// We'll parse the access token to get claims
		roles, username := c.extractRolesFromToken(token.AccessToken)
		session.Set("user_roles", roles)
		session.Set("username", username)

		if err := session.Save(); err != nil {
			log.Printf("OIDC callback error: Failed to save session: %v", err)
			// Clear session on error to prevent corrupted state
			session.Clear()
			session.Save()
			ctx.Redirect(http.StatusFound, "/ui/login?error=session_save_failed")
			return
		}

		ctx.Redirect(http.StatusFound, "/ui/playground")
	}
}

// RequireAuth middleware checks if user is authenticated
func (c *OIDCClient) RequireAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		session := sessions.Default(ctx)
		loggedIn := session.Get("user_logged_in")
		if loggedIn == nil || !loggedIn.(bool) {
			ctx.Redirect(http.StatusFound, "/ui/login")
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// RequireRole middleware checks if user has required role
func (c *OIDCClient) RequireRole(role string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		session := sessions.Default(ctx)
		roles, ok := session.Get("user_roles").([]string)
		if !ok {
			ctx.Redirect(http.StatusFound, "/ui/login")
			ctx.Abort()
			return
		}

		hasRole := false
		for _, r := range roles {
			if r == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: missing role " + role})
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}

// LogoutHandler handles logout
func (c *OIDCClient) LogoutHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		session := sessions.Default(ctx)
		session.Clear()
		session.Save()
		ctx.Redirect(http.StatusFound, "/ui/login")
	}
}

// ClearSessionHandler clears the session (useful for troubleshooting)
func (c *OIDCClient) ClearSessionHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		session := sessions.Default(ctx)
		session.Clear()
		if err := session.Save(); err != nil {
			log.Printf("Error clearing session: %v", err)
		}
		ctx.Redirect(http.StatusFound, "/ui/login")
	}
}

func (c *OIDCClient) extractRolesFromToken(accessToken string) ([]string, string) {
	// Parse JWT token to extract claims
	// We'll use a simple base64 decode approach for the payload
	parts := strings.Split(accessToken, ".")
	if len(parts) != 3 {
		return []string{}, ""
	}

	// Decode payload (add padding if needed)
	payload := parts[1]
	if len(payload)%4 != 0 {
		payload += strings.Repeat("=", 4-len(payload)%4)
	}

	decoded, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		// Try standard base64
		decoded, err = base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return []string{}, ""
		}
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(decoded, &claims); err != nil {
		return []string{}, ""
	}

	// Extract username
	username := ""
	if u, ok := claims["preferred_username"].(string); ok {
		username = u
	}

	// Extract roles
	roles := []string{}
	if realmAccess, ok := claims["realm_access"].(map[string]interface{}); ok {
		if rolesList, ok := realmAccess["roles"].([]interface{}); ok {
			for _, role := range rolesList {
				if roleStr, ok := role.(string); ok {
					roles = append(roles, roleStr)
				}
			}
		}
	}

	return roles, username
}

func generatePKCEVerifier() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func generatePKCEChallenge(verifier string) string {
	h := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

func generateState() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

