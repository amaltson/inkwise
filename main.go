package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/bmaupin/go-epub"
)

type ReadwiseResponse struct {
	Results []Article `json:"results"`
}

type Article struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	SourceUrl   string `json:"source_url"`
	HtmlContent string `json:"html_content"`
}

func main() {
	token := os.Getenv("READWISE_TOKEN")
	if token == "" {
		log.Fatal("READWISE_TOKEN environment variable is required")
	}

	fmt.Println("Fetching articles from Readwise...")

	req, err := http.NewRequest("GET", "https://readwise.io/api/v3/list/?withHtmlContent=true", nil)
	if err != nil {
		log.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Add("Authorization", "Token "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		log.Fatalf("Error from API: %d - %s", resp.StatusCode, string(body))
	}

	var readwiseResp ReadwiseResponse
	if err := json.NewDecoder(resp.Body).Decode(&readwiseResp); err != nil {
		log.Fatalf("Failed to decode response: %v", err)
	}

	if len(readwiseResp.Results) == 0 {
		fmt.Println("No articles found in your Readwise Reader.")
		return
	}

	// Just take the first article for testing
	article := readwiseResp.Results[0]
	fmt.Printf("Generating EPUB for: %s by %s\n", article.Title, article.Author)

	e := epub.NewEpub(article.Title)
	if article.Author != "" {
		e.SetAuthor(article.Author)
	}

	// Parse HTML and process images
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(article.HtmlContent))
	if err != nil {
		log.Fatalf("Failed to parse HTML: %v", err)
	}

	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if exists && src != "" {
			// Skip data URIs or already internal paths if any
			if strings.HasPrefix(src, "http") {
				fmt.Printf("Downloading image: %s\n", src)
				internalPath, err := e.AddImage(src, "")
				if err != nil {
					fmt.Printf("Warning: Failed to add image %s: %v\n", src, err)
				} else {
					s.SetAttr("src", internalPath)
					s.RemoveAttr("srcset")
					s.RemoveAttr("sizes")
				}
			}
		}
	})

	modifiedHtml, err := doc.Html()
	if err != nil {
		log.Fatalf("Failed to generate modified HTML: %v", err)
	}

	htmlBody := fmt.Sprintf(`<h1>%s</h1>%s`, article.Title, modifiedHtml)
	
	_, err = e.AddSection(htmlBody, article.Title, "", "")
	if err != nil {
		log.Fatalf("Failed to add section: %v", err)
	}

	filename := "test_article.epub"
	err = e.Write(filename)
	if err != nil {
		log.Fatalf("Failed to write EPUB: %v", err)
	}

	fmt.Printf("Successfully created %s\n", filename)
}
