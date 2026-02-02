package handlers

import (
	"io"
	"net/http"
	"net/url"

	"github.com/liveevent-platform/shared/logger"
	"go.uber.org/zap"
)

// ProxyHandler handles proxying requests to backend services
type ProxyHandler struct {
	targetURL *url.URL
}

// NewProxyHandler creates a new proxy handler
func NewProxyHandler(target string) (*ProxyHandler, error) {
	targetURL, err := url.Parse(target)
	if err != nil {
		return nil, err
	}

	return &ProxyHandler{
		targetURL: targetURL,
	}, nil
}

// ServeHTTP proxies the request to the target service
func (p *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Create new request to target service
	targetURL := *p.targetURL
	targetURL.Path = r.URL.Path
	targetURL.RawQuery = r.URL.RawQuery

	proxyReq, err := http.NewRequest(r.Method, targetURL.String(), r.Body)
	if err != nil {
		logger.Error("Failed to create proxy request", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Copy headers
	for key, values := range r.Header {
		for _, value := range values {
			proxyReq.Header.Add(key, value)
		}
	}

	// Send request
	client := &http.Client{}
	resp, err := client.Do(proxyReq)
	if err != nil {
		logger.Error("Failed to proxy request", zap.Error(err))
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// Set status code
	w.WriteHeader(resp.StatusCode)

	// Copy response body
	io.Copy(w, resp.Body)
}
