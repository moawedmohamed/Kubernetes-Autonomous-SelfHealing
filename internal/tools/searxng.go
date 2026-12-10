package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type SearXNGTool struct {
	BaseURL string
	Client  *http.Client
}

type SearchResult struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	URL     string `json:"url"`
}

type SearchResponse struct {
	Results []SearchResult `json:"results"`
}

func (t SearXNGTool) Name() string {
	return "web_search"
}

func (t SearXNGTool) Description() string {
	return "Search the web for information. Input should be a search query."
}

func (t SearXNGTool) Call(ctx context.Context, query string) (string, error) {
	log.Println("[TOOL] web_search was called")
	log.Printf("[TOOL] Search query: %q", query)
	endpoint := strings.TrimRight(t.BaseURL, "/") + "/search?q=" +
		url.QueryEscape(query) + "&format=json"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}

	client := t.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[TOOL] web_search unavailable: %v", err)
		return fmt.Sprintf("web search is currently unavailable: %v", err), nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("[TOOL] web_search returned status: %s", resp.Status)
		return fmt.Sprintf("web search is currently unavailable (status %s)", resp.Status), nil
	}

	var result SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("[TOOL] web_search returned unreadable response: %v", err)
		return fmt.Sprintf("web search returned an unreadable response: %v", err), nil
	}

	var output string

	maxResults := 5
	for i, item := range result.Results {
		if i >= maxResults {
			break
		}
		content := item.Content
		if len(content) > 400 {
			content = content[:400]
		}
		output += fmt.Sprintf(
			"Title: %s\nDescription: %s\nURL: %s\n\n",
			item.Title,
			content,
			item.URL,
		)
	}
	log.Printf("[TOOL] Search results length: %d", len(output))
	return output, nil
}
