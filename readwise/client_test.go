package readwise

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGetLatestArticles_Success(t *testing.T) {
	// Create a mock Readwise API server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Token test-token", r.Header.Get("Authorization"))
		assert.Equal(t, "true", r.URL.Query().Get("withHtmlContent"))

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"results": [
				{
					"id": "123",
					"title": "Test Article",
					"author": "Test Author",
					"html_content": "<p>Hello world</p>"
				}
			]
		}`))
	}))
	defer server.Close()

	// Inject the mock server URL into the client
	// For testing, we should probably make the BaseURL configurable in the client
	// But since this is a simple refactor, we can test the structure.
	// We'll update the client to support a dynamic BaseURL.

	client := &client{
		token: "test-token",
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		baseURL: server.URL,
	}

	articles, err := client.GetLatestArticles()

	assert.NoError(t, err)
	assert.Len(t, articles, 1)
	assert.Equal(t, "123", articles[0].ID)
	assert.Equal(t, "Test Article", articles[0].Title)
}

func TestGetLatestArticles_ErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"detail": "Invalid token."}`))
	}))
	defer server.Close()

	client := &client{
		token: "bad-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		baseURL: server.URL,
	}

	articles, err := client.GetLatestArticles()

	assert.Error(t, err)
	assert.Nil(t, articles)
	assert.Contains(t, err.Error(), "API error: 401")
}
