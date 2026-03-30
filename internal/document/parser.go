package document

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"missay_Go_rag/internal/model"
)

type Parser struct{}

func NewParser() *Parser {
	return &Parser{}
}

func (p *Parser) Supports(ext string) bool {
	ext = strings.ToLower(strings.TrimSpace(ext))
	return ext == ".md" || ext == ".txt"
}

func (p *Parser) Parse(ctx context.Context, filePath string) (model.ParseResult, error) {
	select {
	case <-ctx.Done():
		return model.ParseResult{}, ctx.Err()
	default:
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	if !p.Supports(ext) {
		return model.ParseResult{}, fmt.Errorf("unsupported file type: %s", ext)
	}

	raw, err := os.ReadFile(filePath)
	if err != nil {
		return model.ParseResult{}, err
	}
	content := normalizeText(string(raw))
	if strings.TrimSpace(content) == "" {
		return model.ParseResult{}, fmt.Errorf("empty document")
	}

	switch ext {
	case ".txt":
		return ParseText(content), nil
	case ".md":
		return ParseMarkdown(content), nil
	default:
		return model.ParseResult{}, fmt.Errorf("unsupported file type: %s", ext)
	}
}

func ParseText(content string) model.ParseResult {
	content = strings.TrimSpace(normalizeText(content))
	title := firstNonEmptyLine(content)
	if title == "" {
		title = "Untitled"
	}

	return model.ParseResult{
		Title:     title,
		PlainText: content,
		Sections: []model.Section{
			{
				Title:   title,
				Level:   1,
				Order:   0,
				Content: content,
			},
		},
	}
}

func ParseMarkdown(content string) model.ParseResult {
	content = normalizeText(content)
	lines := strings.Split(content, "\n")

	title := "Untitled"
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			title = strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
			break
		}
	}

	sections := make([]model.Section, 0)
	currentTitle := title
	currentLevel := 1
	var body []string

	order := 0
	flush := func() {
		joined := strings.TrimSpace(strings.Join(body, "\n"))
		if joined == "" {
			return
		}
		sections = append(sections, model.Section{
			Title:   currentTitle,
			Level:   currentLevel,
			Order:   order,
			Content: joined,
		})
		order++
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if heading, level, ok := parseHeading(trimmed); ok {
			flush()
			currentTitle = heading
			currentLevel = level
			body = body[:0]
			continue
		}
		body = append(body, line)
	}
	flush()

	if len(sections) == 0 {
		plain := strings.TrimSpace(content)
		if plain == "" {
			return model.ParseResult{Title: title}
		}
		sections = append(sections, model.Section{
			Title:   title,
			Level:   1,
			Order:   0,
			Content: plain,
		})
	}

	plainParts := make([]string, 0, len(sections))
	for _, section := range sections {
		plainParts = append(plainParts, section.Content)
	}

	return model.ParseResult{
		Title:     title,
		PlainText: strings.TrimSpace(strings.Join(plainParts, "\n\n")),
		Sections:  sections,
	}
}

func parseHeading(line string) (title string, level int, ok bool) {
	if strings.HasPrefix(line, "# ") {
		return strings.TrimSpace(strings.TrimPrefix(line, "# ")), 1, true
	}
	if strings.HasPrefix(line, "### ") {
		return strings.TrimSpace(strings.TrimPrefix(line, "### ")), 3, true
	}
	if strings.HasPrefix(line, "## ") {
		return strings.TrimSpace(strings.TrimPrefix(line, "## ")), 2, true
	}
	return "", 0, false
}

func firstNonEmptyLine(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
	}
	return ""
}

func normalizeText(content string) string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")
	return content
}
