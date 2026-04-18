package readwise

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)

// Article represents a saved article in Readwise Reader
type Article struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	SourceUrl   string `json:"source_url"`
	HtmlContent string `json:"html_content"`
}

type listResponse struct {
	Results []Article `json:"results"`
}

// Gateway defines the interface for interacting with Readwise API
type Gateway interface {
	GetLatestArticles() ([]Article, error)
}

type client struct {
	token      string
	baseURL    string
	httpClient *http.Client
}

// NewGateway creates a new instance of the Readwise API Gateway
func NewGateway(token string) Gateway {
	return &client{
		token:   token,
		baseURL: "https://readwise.io/api/v3",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetLatestArticles fetches articles with their HTML content
func (c *client) GetLatestArticles() ([]Article, error) {
	url := fmt.Sprintf("%s/list/?withHtmlContent=true", c.baseURL)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Add("Authorization", "Token "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	var readwiseResp listResponse
	if err := json.NewDecoder(resp.Body).Decode(&readwiseResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return readwiseResp.Results, nil
}
