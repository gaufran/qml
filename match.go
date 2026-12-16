package main

import (
	"sort"
	"strings"
	"unicode"
)

const (
	scoreExact    = 1000
	scorePrefix   = 800
	scoreInitials = 600
	scoreWord     = 400
	scoreFuzzy    = 200
)

func search(apps []App, query string, limit int) []App {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil
	}
	type hit struct {
		app   App
		score int
	}
	var hits []hit
	for _, app := range apps {
		if s := score(query, app.Name); s > 0 {
			hits = append(hits, hit{app, s})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return strings.ToLower(hits[i].app.Name) < strings.ToLower(hits[j].app.Name)
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	results := make([]App, len(hits))
	for i, h := range hits {
		results[i] = h.app
	}
	return results
}

func score(query, name string) int {
	lower := strings.ToLower(name)
	words := splitWords(name)
	switch {
	case lower == query:
		return scoreExact
	case strings.HasPrefix(lower, query):
		return scorePrefix - len(lower)
	case strings.HasPrefix(initials(words), query):
		return scoreInitials - len(words)
	case anyWordHasPrefix(words, query):
		return scoreWord - len(lower)
	}
	if gaps, ok := subsequence(query, lower); ok {
		return max(scoreFuzzy-gaps-len(lower), 1)
	}
	return 0
}

func splitWords(name string) []string {
	var words []string
	var current []rune
	runes := []rune(name)
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			if len(current) > 0 {
				words = append(words, strings.ToLower(string(current)))
				current = nil
			}
			continue
		}
		if i > 0 && unicode.IsUpper(r) && unicode.IsLower(runes[i-1]) && len(current) > 0 {
			words = append(words, strings.ToLower(string(current)))
			current = nil
		}
		current = append(current, r)
	}
	if len(current) > 0 {
		words = append(words, strings.ToLower(string(current)))
	}
	return words
}

func initials(words []string) string {
	var b strings.Builder
	for _, w := range words {
		r := []rune(w)
		b.WriteRune(r[0])
	}
	return b.String()
}

func anyWordHasPrefix(words []string, query string) bool {
	for _, w := range words {
		if strings.HasPrefix(w, query) {
			return true
		}
	}
	return false
}

func subsequence(query, text string) (int, bool) {
	q := []rune(query)
	gaps, qi, last := 0, 0, -1
	for i, r := range []rune(text) {
		if qi == len(q) {
			break
		}
		if r == q[qi] {
			if last >= 0 {
				gaps += i - last - 1
			}
			last = i
			qi++
		}
	}
	return gaps, qi == len(q)
}
