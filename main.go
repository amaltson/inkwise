package main

import (
	"fmt"
	"log"
	"os"

	"github.com/arthur/inkwise/epub"
	"github.com/arthur/inkwise/readwise"
)

func main() {
	token := os.Getenv("READWISE_TOKEN")
	if token == "" {
		log.Fatal("READWISE_TOKEN environment variable is required")
	}

	fmt.Println("Initializing Inkwise...")

	// Initialize gateways and generators
	readwiseGateway := readwise.NewGateway(token)
	epubGenerator := epub.NewGenerator()

	fmt.Println("Fetching articles from Readwise...")
	articles, err := readwiseGateway.GetLatestArticles()
	if err != nil {
		log.Fatalf("Failed to fetch articles: %v", err)
	}

	if len(articles) == 0 {
		fmt.Println("No articles found in your Readwise Reader.")
		return
	}

	// Just take the first article for testing
	article := articles[0]
	fmt.Printf("Generating EPUB for: %s by %s\n", article.Title, article.Author)

	filename := "test_article.epub"
	err = epubGenerator.Generate(article, filename)
	if err != nil {
		log.Fatalf("Failed to generate EPUB: %v", err)
	}

	fmt.Printf("Successfully created %s\n", filename)
}
