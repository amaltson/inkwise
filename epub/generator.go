package epub

import (
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/arthur/inkwise/readwise"
	goepub "github.com/bmaupin/go-epub"
)

// Generator defines the interface for creating EPUB files
type Generator interface {
	Generate(article readwise.Article, outPath string) error
}

type generator struct{}

// NewGenerator creates a new EPUB generator
func NewGenerator() Generator {
	return &generator{}
}

// Generate converts a Readwise Article into an EPUB file and saves it to outPath
func (g *generator) Generate(article readwise.Article, outPath string) error {
	e := goepub.NewEpub(article.Title)
	if article.Author != "" {
		e.SetAuthor(article.Author)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(article.HtmlContent))
	if err != nil {
		return fmt.Errorf("failed to parse HTML: %w", err)
	}

	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if exists && src != "" {
			if strings.HasPrefix(src, "http") {
				internalPath, err := e.AddImage(src, "")
				if err != nil {
					// We log but don't fail the whole EPUB generation for one bad image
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
		return fmt.Errorf("failed to generate modified HTML: %w", err)
	}

	htmlBody := fmt.Sprintf(`<h1>%s</h1>%s`, article.Title, modifiedHtml)

	_, err = e.AddSection(htmlBody, article.Title, "", "")
	if err != nil {
		return fmt.Errorf("failed to add section: %w", err)
	}

	err = e.Write(outPath)
	if err != nil {
		return fmt.Errorf("failed to write EPUB: %w", err)
	}

	return nil
}
