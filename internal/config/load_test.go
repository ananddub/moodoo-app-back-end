package config

import (
	"fmt"
	"testing"
)

func TestLoad(t *testing.T) {
	cfg := loadJWTConfig()
	fmt.Printf("JWT Config: %+v\n", cfg)
}
