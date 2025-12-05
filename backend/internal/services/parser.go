package services

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/ledongthuc/pdf"
	"golang.org/x/net/html"
)

// FileParser extracts text content from various file formats
type FileParser struct{}

func NewFileParser() *FileParser {
	return &FileParser{}
}

// ParseResult contains the extracted text and metadata
type ParseResult struct {
	Content     string
	Title       string
	ContentType string
	PageCount   int
	WordCount   int
}

// Parse extracts text from a file based on its content type or extension
func (p *FileParser) Parse(ctx context.Context, filename string, contentType string, content io.Reader) (*ParseResult, error) {
	// Read all content into memory
	data, err := io.ReadAll(content)
	if err != nil {
		return nil, fmt.Errorf("read content: %w", err)
	}

	// Determine file type from content type or extension
	ext := strings.ToLower(filepath.Ext(filename))

	var result *ParseResult

	switch {
	case contentType == "application/pdf" || ext == ".pdf":
		result, err = p.parsePDF(data)
	case contentType == "text/html" || ext == ".html" || ext == ".htm":
		result, err = p.parseHTML(data)
	case contentType == "text/plain" || ext == ".txt":
		result, err = p.parseText(data)
	case contentType == "text/markdown" || ext == ".md":
		result, err = p.parseText(data) // Treat markdown as text
	case contentType == "text/csv" || ext == ".csv":
		result, err = p.parseText(data)
	case strings.HasPrefix(contentType, "application/vnd.openxmlformats-officedocument"):
		// Office documents - would need additional libraries
		result, err = p.parseOfficeDoc(data, ext)
	default:
		// Try to parse as text
		result, err = p.parseText(data)
	}

	if err != nil {
		return nil, err
	}

	result.ContentType = contentType
	result.WordCount = len(strings.Fields(result.Content))

	// Use filename as title if not extracted
	if result.Title == "" {
		result.Title = strings.TrimSuffix(filename, ext)
	}

	return result, nil
}

func (p *FileParser) parsePDF(data []byte) (*ParseResult, error) {
	reader := bytes.NewReader(data)
	pdfReader, err := pdf.NewReader(reader, int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open PDF: %w", err)
	}

	var textBuilder strings.Builder
	numPages := pdfReader.NumPage()

	for i := 1; i <= numPages; i++ {
		page := pdfReader.Page(i)
		if page.V.IsNull() {
			continue
		}

		text, err := page.GetPlainText(nil)
		if err != nil {
			continue // Skip pages that can't be parsed
		}

		textBuilder.WriteString(text)
		textBuilder.WriteString("\n\n")
	}

	return &ParseResult{
		Content:   strings.TrimSpace(textBuilder.String()),
		PageCount: numPages,
	}, nil
}

func (p *FileParser) parseHTML(data []byte) (*ParseResult, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse HTML: %w", err)
	}

	var textBuilder strings.Builder
	var title string

	var extractText func(*html.Node)
	extractText = func(n *html.Node) {
		if n.Type == html.ElementNode {
			// Skip script and style elements
			if n.Data == "script" || n.Data == "style" {
				return
			}
			// Extract title
			if n.Data == "title" && n.FirstChild != nil {
				title = n.FirstChild.Data
			}
		}

		if n.Type == html.TextNode {
			text := strings.TrimSpace(n.Data)
			if text != "" {
				textBuilder.WriteString(text)
				textBuilder.WriteString(" ")
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			extractText(c)
		}

		// Add line breaks after block elements
		if n.Type == html.ElementNode {
			switch n.Data {
			case "p", "div", "br", "h1", "h2", "h3", "h4", "h5", "h6", "li":
				textBuilder.WriteString("\n")
			}
		}
	}

	extractText(doc)

	return &ParseResult{
		Content: strings.TrimSpace(textBuilder.String()),
		Title:   title,
	}, nil
}

func (p *FileParser) parseText(data []byte) (*ParseResult, error) {
	content := string(data)

	// Try to extract title from first line
	lines := strings.SplitN(content, "\n", 2)
	title := ""
	if len(lines) > 0 {
		firstLine := strings.TrimSpace(lines[0])
		// Use first line as title if it's reasonably short
		if len(firstLine) > 0 && len(firstLine) < 200 {
			title = firstLine
		}
	}

	return &ParseResult{
		Content: strings.TrimSpace(content),
		Title:   title,
	}, nil
}

func (p *FileParser) parseOfficeDoc(data []byte, ext string) (*ParseResult, error) {
	// For now, return an error suggesting the file type isn't supported
	// In production, you'd use libraries like:
	// - github.com/unidoc/unioffice for docx, xlsx, pptx
	// - github.com/nguyenthenguyen/docx for simpler docx parsing

	return nil, fmt.Errorf("office document parsing not yet implemented for %s - please convert to PDF or text", ext)
}

// SupportedFormats returns a list of supported file extensions
func (p *FileParser) SupportedFormats() []string {
	return []string{
		".pdf",
		".txt",
		".md",
		".html",
		".htm",
		".csv",
		// Office formats would go here once implemented
		// ".docx", ".xlsx", ".pptx",
	}
}
