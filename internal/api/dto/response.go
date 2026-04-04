package dto

type Response[T any] struct {
	Status       string `json:"status"`
	Message      string `json:"message"`
	Successfully bool   `json:"successfully"`
	Data         *T     `json:"data,omitempty"`
	Error        any    `json:"error,omitempty"`
}

type Error struct {
	Code       int    `json:"code"`
	Message    string `json:"message"`
	StatusCode int    `json:"-"`
	Error      any    `json:"error,omitempty"`
}

type Empty struct{}
