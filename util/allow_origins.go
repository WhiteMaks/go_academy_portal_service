package util

import "strings"

// ParseAllowOrigins splits a comma-separated list of CORS Allow-Origin values.
func ParseAllowOrigins(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			origins = append(origins, part)
		}
	}
	if len(origins) == 0 {
		return nil
	}
	return origins
}
