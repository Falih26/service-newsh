package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const ExpectedAPIName = "NEWSH"

type introspectRequest struct {
	Token         string `json:"token"`
	RequiredScope string `json:"required_scope,omitempty"`
}

type introspectData struct {
	Active          bool     `json:"active"`
	Subject         string   `json:"sub"`
	ApplicationID   string   `json:"application_id"`
	ApplicationName string   `json:"application_name"`
	APIName         string   `json:"api_name"`
	Scopes          []string `json:"scopes"`
	ExpiresAt       int64    `json:"exp"`
	Message         string   `json:"message"`
}

type introspectAPIResponse struct {
	Status  bool           `json:"status"`
	Message string         `json:"message"`
	Data    introspectData `json:"data"`
}

// IntrospectVerifier verifies incoming Bearer tokens against an external Developer Portal Auth Service.
// This service never touches the Developer Portal database or JWT signing secret.
type IntrospectVerifier struct {
	introspectURL string
	httpClient    *http.Client
}

func NewIntrospectVerifier(introspectURL string) *IntrospectVerifier {
	return &IntrospectVerifier{
		introspectURL: strings.TrimSpace(introspectURL),
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (v *IntrospectVerifier) verify(ctx context.Context, authHeader, requiredScope string) (*introspectData, int, error) {
	payloadBytes, err := json.Marshal(introspectRequest{
		Token:         authHeader,
		RequiredScope: requiredScope,
	})
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("failed to marshal introspect request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.introspectURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("invalid introspect URL: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return nil, http.StatusBadGateway, fmt.Errorf("unable to reach auth service: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, http.StatusBadGateway, fmt.Errorf("failed to read auth service response: %w", err)
	}

	var parsed introspectAPIResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, http.StatusBadGateway, fmt.Errorf("invalid auth service response: %w", err)
	}

	return &parsed.Data, resp.StatusCode, nil
}

// RequireScope enforces that a request carries a valid token from the Developer Portal Auth Service
// issued for the NEWSH product and containing requiredScope.
func (v *IntrospectVerifier) RequireScope(requiredScope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"status":  false,
				"message": "missing Authorization Bearer token",
			})
			return
		}

		data, statusCode, err := v.verify(c.Request.Context(), authHeader, requiredScope)
		if err != nil {
			c.AbortWithStatusJSON(statusCode, gin.H{
				"status":  false,
				"message": err.Error(),
			})
			return
		}

		if !data.Active {
			errStatus := http.StatusUnauthorized
			if data.Subject != "" && requiredScope != "" {
				errStatus = http.StatusForbidden
			}
			msg := data.Message
			if msg == "" {
				msg = "invalid or unauthorized token"
			}
			c.AbortWithStatusJSON(errStatus, gin.H{
				"status":  false,
				"message": msg,
			})
			return
		}

		if data.APIName != "" && !strings.EqualFold(strings.TrimSpace(data.APIName), ExpectedAPIName) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"status":  false,
				"message": fmt.Sprintf("token was issued for API %q, expected %q", data.APIName, ExpectedAPIName),
			})
			return
		}

		c.Set("oauth_subject", data.Subject)
		c.Set("oauth_app_id", data.ApplicationID)
		c.Set("oauth_app_name", data.ApplicationName)
		c.Set("oauth_api", data.APIName)
		c.Set("oauth_scopes", data.Scopes)
		c.Next()
	}
}
