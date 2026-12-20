// Copyright (c) 2025 Asher Buk
// SPDX-License-Identifier: MIT

// Package dictionary rewrites misrecognized words in a transcript to the user's spelling
package dictionary

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

var (
	token     = regexp.MustCompile(`[\p{L}\p{M}\p{N}]+|(?s:.)`) // A word or any single character between words
	symbols   = regexp.MustCompile(`[^\p{L}\p{M}\p{N}]+`)
	camelHump = regexp.MustCompile(`(\p{Ll})(\p{Lu})`)
	// Hyphens and the non-breaking space count as a space, every other symbol must match
	separators = strings.NewReplacer("-", " ", "\u2010", " ", "\u2011", " ", "\u00a0", " ")
)

// Apply replaces whole words that match a term or one of its misspellings, ignoring letter case.
// At each position the longest match wins
func Apply(entries map[string][]string, text string) string {
	terms, maxTokens := index(entries)
	tokens := token.FindAllStringIndex(text, -1)
	var out strings.Builder
	last := 0
	for i := 0; i < len(tokens); i++ {
		for n := min(maxTokens, len(tokens)-i); n > 0; n-- {
			start, end := tokens[i][0], tokens[i+n-1][1]
			term, ok := terms[key(text[start:end])]
			if !ok {
				continue
			}
			out.WriteString(text[last:start])
			out.WriteString(term)
			last = end
			i += n - 1
			break
		}
	}
	out.WriteString(text[last:])
	return out.String()
}

// index maps the key of every known spelling to its term and returns the longest token count
func index(entries map[string][]string) (map[string]string, int) {
	terms, maxTokens := map[string]string{}, 0
	// Sorted, so a spelling listed under two terms always resolves the same way
	for _, term := range slices.Sorted(maps.Keys(entries)) {
		spellings := []string{term}
		if spaced := symbols.ReplaceAllString(term, " "); spaced == strings.TrimSpace(spaced) { // "C++" must not claim every "c"
			spellings = append(spellings, spaced, camelHump.ReplaceAllString(term, "$1 $2"), strings.ReplaceAll(term, "-", ""))
		}
		for _, misspelling := range entries[term] {
			spellings = append(spellings, misspelling)
			if strings.HasSuffix(term, ".") { // "acme inc." must not become "Acme, Inc.."
				spellings = append(spellings, strings.TrimSuffix(misspelling, ".")+".")
			}
		}
		for _, spelling := range spellings {
			if k := key(spelling); k != "" {
				terms[k] = term
				maxTokens = max(maxTokens, len(token.FindAllStringIndex(k, -1)))
			}
		}
	}
	return terms, maxTokens
}

// key is the form in which spellings are compared; "" for text with outer spaces, which is never a match
func key(text string) string {
	if text != strings.TrimSpace(text) {
		return ""
	}
	return separators.Replace(strings.ToLower(text))
}
