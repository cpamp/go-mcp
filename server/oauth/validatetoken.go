package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cpamp/go-mcp/server"
)

func validateToken(m server.MCPServerInterface, ctx context.Context, token string) (IntrospectionResponse, error) {
	if m.GetIntrospectionURI() == "" {
		return nil, errors.New("introspection endpoint not configured")
	}

	// Build request
	form := fmt.Sprintf("token=%s", token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.GetIntrospectionURI(), strings.NewReader(form))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// Basic auth with client id/secret is common
	if m.GetIntrospectionClientID() != "" || m.GetIntrospectionSecret() != "" {
		req.SetBasicAuth(m.GetIntrospectionClientID(), m.GetIntrospectionSecret())
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("introspection request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("introspection endpoint returned %d: %s", resp.StatusCode, string(body))
	}

	var ir IntrospectionResponse
	if err := json.Unmarshal(body, &ir); err != nil {
		return nil, fmt.Errorf("failed to parse introspection response: %w", err)
	}
	// RFC7662: active boolean indicates token usability
	if active, ok := ir["active"]; ok {
		switch v := active.(type) {
		case bool:
			if !v {
				return nil, errors.New("token not active")
			}
		default:
			// sometimes active is string "true"/"false" (non-standard). Try handle it.
			if s, ok := v.(string); ok && (s == "true" || s == "1") {
				// treat as active
			} else {
				return nil, errors.New("token not active (non-true active field)")
			}
		}
	} else {
		return nil, errors.New("introspection response missing 'active' field")
	}

	// Validate audience/resource if configured
	if m.GetResourceURI() != "" {
		// prefer "resource" then "aud"
		if res, ok := ir["resource"]; ok {
			switch rt := res.(type) {
			case string:
				if rt != m.GetResourceURI() {
					return nil, errors.New("token resource mismatch")
				}
			case []interface{}:
				found := false
				for _, x := range rt {
					if xs, ok := x.(string); ok && xs == m.GetResourceURI() {
						found = true
						break
					}
				}
				if !found {
					return nil, errors.New("token resource mismatch")
				}
			default:
				return nil, errors.New("unexpected resource field type")
			}
		} else if aud, ok := ir["aud"]; ok {
			switch at := aud.(type) {
			case string:
				if at != m.GetResourceURI() {
					return nil, errors.New("token aud mismatch")
				}
			case []interface{}:
				found := false
				for _, x := range at {
					if xs, ok := x.(string); ok && xs == m.GetResourceURI() {
						found = true
						break
					}
				}
				if !found {
					return nil, errors.New("token aud mismatch")
				}
			default:
				return nil, errors.New("unexpected aud field type")
			}
		} else {
			return nil, errors.New("introspection response missing audience/resource fields")
		}
	}

	return ir, nil
}
