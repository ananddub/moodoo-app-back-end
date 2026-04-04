package customhttptest

import (
	"io"
	"net/http"
)

func Get(url string, body io.Reader, header map[string]string) *http.Request {
	req, err := http.NewRequest("GET", url, body)
	if err != nil {
		return nil
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	return req
}

func Post(url string, body io.Reader, header map[string]string) *http.Request {
	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return nil
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	return req
}

func Put(url string, body io.Reader, header map[string]string) *http.Request {
	req, err := http.NewRequest("PUT", url, body)
	if err != nil {
		return nil
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	return req
}

func Delete(url string, body io.Reader, header map[string]string) *http.Request {
	req, err := http.NewRequest("DELETE", url, body)
	if err != nil {
		return nil
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	return req
}

func Patch(url string, body io.Reader, header map[string]string) *http.Request {
	req, err := http.NewRequest("PATCH", url, body)
	if err != nil {
		return nil
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	return req
}
func Options(url string, body io.Reader, header map[string]string) *http.Request {
	req, err := http.NewRequest("OPTIONS", url, body)
	if err != nil {
		return nil
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	return req
}
