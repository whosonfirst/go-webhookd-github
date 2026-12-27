package github

import (
	"fmt"
	"net/url"
	"regexp"
)

type haltPatterns []*regexp.Regexp

func parseHaltPatterns(q url.Values, key string) (haltPatterns, error) {
	var patterns haltPatterns
	for _, value := range q[key] {
		if value == "" {
			continue
		}
		r, err := regexp.Compile(value)
		if err != nil {
			return nil, fmt.Errorf("Failed to parse ?%s= parameter, %w", key, err)
		}
		patterns = append(patterns, r)
	}
	return patterns, nil
}

func (patterns haltPatterns) match(value string) bool {
	for _, r := range patterns {
		if r.MatchString(value) {
			return true
		}
	}
	return false
}
