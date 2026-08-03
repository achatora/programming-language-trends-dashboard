package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const (
	minYear = 2015
	maxYear = 2024
)

type queryValidationError struct {
	code    string
	message string
}

func (e queryValidationError) Error() string {
	return e.message
}

func parseYearParam(value string, key string, fallback *int) (*int, error) {
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return nil, queryValidationError{
			code:    "invalid_query_parameter",
			message: fmt.Sprintf("%s must be an integer between %d and %d", key, minYear, maxYear),
		}
	}
	if parsed < minYear || parsed > maxYear {
		return nil, queryValidationError{
			code:    "invalid_query_parameter",
			message: fmt.Sprintf("%s must be between %d and %d", key, minYear, maxYear),
		}
	}

	return &parsed, nil
}

func parseYearRange(r *http.Request) (int, int, error) {
	defaultStart := minYear
	defaultEnd := maxYear

	start, err := parseYearParam(r.URL.Query().Get("start_year"), "start_year", &defaultStart)
	if err != nil {
		return 0, 0, err
	}
	end, err := parseYearParam(r.URL.Query().Get("end_year"), "end_year", &defaultEnd)
	if err != nil {
		return 0, 0, err
	}
	if *start > *end {
		return 0, 0, queryValidationError{
			code:    "invalid_query_parameter",
			message: "start_year must be less than or equal to end_year",
		}
	}

	return *start, *end, nil
}

func parseLanguagesParam(value string) ([]string, error) {
	if value == "" {
		return nil, queryValidationError{
			code:    "invalid_query_parameter",
			message: "languages is required",
		}
	}

	parts := strings.Split(value, ",")
	results := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(strings.ToLower(part))
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; exists {
			continue
		}
		seen[trimmed] = struct{}{}
		results = append(results, trimmed)
	}

	if len(results) == 0 {
		return nil, queryValidationError{
			code:    "invalid_query_parameter",
			message: "languages must include at least one language slug",
		}
	}

	return results, nil
}

func parseSource(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func parseSortOrder(value string) string {
	if strings.EqualFold(value, "desc") {
		return "desc"
	}
	return "asc"
}
