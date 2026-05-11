package shopify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// VerifyHMAC verifies Shopify OAuth HMAC signature
func VerifyHMAC(query url.Values, secret string) bool {
	hmacValue := query.Get("hmac")
	if hmacValue == "" {
		return false
	}

	query.Del("hmac")
	query.Del("signature")

	keys := make([]string, 0, len(query))
	for k := range query {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, query.Get(k)))
	}
	message := strings.Join(parts, "&")

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))
	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(hmacValue), []byte(expected))
}

// BuildInstallURL builds the Shopify app install OAuth URL
func BuildInstallURL(shop, apiKey, redirectURI, scopes string, nonce string) string {
	params := url.Values{}
	params.Set("client_id", apiKey)
	params.Set("scope", scopes)
	params.Set("redirect_uri", redirectURI)
	if nonce != "" {
		params.Set("state", nonce)
	}

	return fmt.Sprintf("https://%s/admin/oauth/authorize?%s", shop, params.Encode())
}

// ExchangeCodeForToken exchanges OAuth code for access token
func ExchangeCodeForToken(ctx context.Context, shop, clientID, clientSecret, code string) (*AccessTokenResponse, error) {
	payload := map[string]string{
		"client_id":     clientID,
		"client_secret": clientSecret,
		"code":          code,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal payload: %w", err)
	}

	tokenURL := fmt.Sprintf("https://%s/admin/oauth/access_token", shop)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{Timeout: 10 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("token request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange failed: %s", string(respBody))
	}

	var tokenResp AccessTokenResponse
	if err := json.Unmarshal(respBody, &tokenResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return &tokenResp, nil
}

// AccessTokenResponse represents Shopify OAuth token response
type AccessTokenResponse struct {
	AccessToken string   `json:"access_token"`
	Scope       string   `json:"scope"`
	ExpiresIn   int      `json:"expires_in,omitempty"`
	AssociatedUserScope string `json:"associated_user_scope,omitempty"`
	AssociatedUser struct {
		ID            int64  `json:"id"`
		FirstName     string `json:"first_name"`
		LastName      string `json:"last_name"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		AccountOwner  bool   `json:"account_owner"`
		Locale        string `json:"locale"`
		Collaborator  bool   `json:"collaborator"`
	} `json:"associated_user,omitempty"`
}
