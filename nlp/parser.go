// This file should be at: agentic-tower/nlp/parser.go
package nlp

import (
	"regexp"
	"strings"
)

// Parser is responsible for cleaning and tokenizing raw text input.
type Parser struct {
	// A regex to split text by spaces and punctuation, while keeping words.
	tokenRegex *regexp.Regexp
}

// NewParser creates a new NLP parser.
func NewParser() *Parser {
	// This regex will split on spaces and remove common punctuation.
	re := regexp.MustCompile(`[^\w']+|'s|'t|'re|'ve|'m|'ll|'d`)
	return &Parser{
		tokenRegex: re,
	}
}

// Parse takes a raw command string and returns a slice of cleaned, lowercased tokens.
func (p *Parser) Parse(command string) []string {
	// Convert to lowercase for case-insensitive matching.
	lowerCmd := strings.ToLower(command)

	// Split the string into tokens based on the regex.
	tokens := p.tokenRegex.Split(lowerCmd, -1)

	// Filter out any empty strings that might result from the split.
	var cleanedTokens []string
	for _, token := range tokens {
		if token != "" {
			cleanedTokens = append(cleanedTokens, token)
		}
	}

	return cleanedTokens
}
