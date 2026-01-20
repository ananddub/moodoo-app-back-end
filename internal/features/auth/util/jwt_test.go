package util

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateToken(t *testing.T) {
	secret := "testsecret"
	userID := "12345"
	accessTTL := 15 * time.Minute
	refreshTTL := 7 * 24 * time.Hour

	td, err := GenerateToken(userID, accessTTL, refreshTTL, secret)
	assert.NoError(t, err)

	assert.NotNil(t, td)
	assert.NotEmpty(t, td.RefreshToken)

	assert.Greater(t, td.AtExpires, time.Now().Unix())
	assert.Greater(t, td.RtExpires, time.Now().Unix())
}

func TestValidateToken(t *testing.T) {
	secret := "testsecret"
	userID := "12345"
	accessTTL := 15 * time.Minute
	refreshTTL := 7 * 24 * time.Hour

	td, err := GenerateToken(userID, accessTTL, refreshTTL, secret)
	assert.NoError(t, err)

	// Validate Access Token
	claims, err := ValidateToken(td.AccessToken, secret)
	assert.NoError(t, err)
	assert.Equal(t, userID, claims["user_id"])

	// Validate Refresh Token
	claims, err = ValidateToken(td.RefreshToken, secret)
	assert.NoError(t, err)
	assert.Equal(t, "refresh", claims["type"])
}
