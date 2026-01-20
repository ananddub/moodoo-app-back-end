package util

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenDetails struct {
	AccessToken  string
	RefreshToken string
	AccessUUID   string
	RefreshUUID  string
	AtExpires    int64
	RtExpires    int64
}

type Claims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

func GenerateToken(userID string, accessTTL, refreshTTL time.Duration, secret string) (*TokenDetails, error) {
	td := &TokenDetails{}

	td.AtExpires = time.Now().Add(accessTTL).Unix()
	td.RtExpires = time.Now().Add(refreshTTL).Unix()
	td.AccessUUID = uuid.NewString()
	td.RefreshUUID = uuid.NewString()

	// Access Token Claims
	atClaims := jwt.MapClaims{
		"user_id":     userID,
		"access_uuid": td.AccessUUID,
		"exp":         td.AtExpires,
		"iat":         time.Now().Unix(),
		"type":        "access",
	}

	at := jwt.NewWithClaims(jwt.SigningMethodHS256, atClaims)
	var err error
	td.AccessToken, err = at.SignedString([]byte(secret))
	if err != nil {
		return nil, err
	}

	// Refresh Token Claims
	rtClaims := jwt.MapClaims{
		"user_id":      userID,
		"refresh_uuid": td.RefreshUUID,
		"exp":          td.RtExpires,
		"iat":          time.Now().Unix(),
		"type":         "refresh",
	}

	rt := jwt.NewWithClaims(jwt.SigningMethodHS256, rtClaims)
	td.RefreshToken, err = rt.SignedString([]byte(secret))
	if err != nil {
		return nil, err
	}

	return td, nil
}

func ValidateToken(tokenString, secret string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	return claims, nil
}
