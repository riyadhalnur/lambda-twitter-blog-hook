package main

import (
	"strings"
	"unicode"
)

// Reserve two positions for non-ASCII characters to avoid overflowing
// the budget with wide characters. Never split a tag or the post link.
func textWeight(text string) int {
	weight := 0
	for _, r := range text {
		weight++
		if r > unicode.MaxASCII {
			weight++
		}
	}
	return weight
}

func withHashtags(tweet, link string, footer []string) (string, bool) {
	remaining := 280 - textWeight(tweet)
	// A short URL still uses a full shortened link.
	if length := textWeight(link); length < 23 {
		remaining -= 23 - length
	}
	if remaining < 0 {
		return "", false
	}

	seen := make(map[string]bool)
	for _, line := range footer {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 || !strings.EqualFold(strings.TrimSpace(parts[0]), "tags") {
			continue
		}
		for _, raw := range strings.Split(parts[1], ",") {
			tag := strings.Map(func(r rune) rune {
				if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
					return r
				}
				return -1
			}, raw)
			key := strings.ToLower(tag)
			cost := 2 + textWeight(tag) // space and hash
			if seen[key] || cost > remaining || strings.IndexFunc(tag, unicode.IsLetter) < 0 {
				continue
			}
			tweet += " #" + tag
			remaining -= cost
			seen[key] = true
		}
	}
	return tweet, true
}
