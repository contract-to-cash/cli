package tpl

import (
	"strings"
	"text/template"
	"unicode"
)

// FuncMap returns template functions for name transformations.
func FuncMap() template.FuncMap {
	return template.FuncMap{
		"toCamel":      ToCamel,
		"toLowerCamel": ToLowerCamel,
		"toSnake":      ToSnake,
		"toPackage":    ToPackage,
		"toLower":      strings.ToLower,
		"toUpper":      strings.ToUpper,
		"join":         strings.Join,
		"contains":     strings.Contains,
	}
}

// ToCamel converts "my-service" or "my_service" to "MyService".
func ToCamel(s string) string {
	words := splitWords(s)
	var b strings.Builder
	for _, w := range words {
		if w == "" {
			continue
		}
		b.WriteString(strings.ToUpper(w[:1]) + strings.ToLower(w[1:]))
	}
	return b.String()
}

// ToLowerCamel converts "my-service" to "myService".
func ToLowerCamel(s string) string {
	c := ToCamel(s)
	if c == "" {
		return ""
	}
	return strings.ToLower(c[:1]) + c[1:]
}

// ToSnake converts "my-service" or "MyService" to "my_service".
func ToSnake(s string) string {
	words := splitWords(s)
	for i, w := range words {
		words[i] = strings.ToLower(w)
	}
	return strings.Join(words, "_")
}

// ToPackage converts "my-service" to "myservice" (valid Go package name).
func ToPackage(s string) string {
	words := splitWords(s)
	var b strings.Builder
	for _, w := range words {
		b.WriteString(strings.ToLower(w))
	}
	return b.String()
}

func splitWords(s string) []string {
	// Replace hyphens and underscores with spaces, then split on camelCase boundaries.
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, "_", " ")

	var words []string
	var current strings.Builder
	for i, r := range s {
		if r == ' ' {
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
			continue
		}
		if unicode.IsUpper(r) && i > 0 {
			prev := rune(s[i-1])
			if unicode.IsLower(prev) || prev == ' ' {
				if current.Len() > 0 {
					words = append(words, current.String())
					current.Reset()
				}
			}
		}
		current.WriteRune(r)
	}
	if current.Len() > 0 {
		words = append(words, current.String())
	}
	return words
}
