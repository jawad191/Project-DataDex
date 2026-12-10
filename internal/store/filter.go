package store

import (
	"strconv"
	"strings"

	"project-datadex/internal/api"
)

// Filter holds the user's search query and the 3 cumulative filter criteria.
type Filter struct {
	Query       string
	Status      string
	Demographic string
	MinYear     int
}

// ParseFilter reads and validates the URL query parameters.
func ParseFilter(q, status, demographic, minYearRaw string) (Filter, bool) {
	f := Filter{
		Query:       strings.TrimSpace(q),
		Status:      strings.TrimSpace(status),
		Demographic: strings.TrimSpace(demographic),
	}

	if minYearRaw != "" {
		year, err := strconv.Atoi(minYearRaw)
		if err != nil || year < 1900 || year > 2100 {
			return f, false
		}
		f.MinYear = year
	}

	return f, true
}

func matches(m api.Manga, f Filter) bool {
	// FT1: Search across 2 properties (Title or Author)
	if f.Query != "" {
		needle := strings.ToLower(f.Query)
		inTitle := strings.Contains(strings.ToLower(m.Title), needle)
		inAuthor := strings.Contains(strings.ToLower(m.Author), needle)
		if !inTitle && !inAuthor {
			return false
		}
	}

	// FT2: Cumulative filters across 3 properties (Status, Demographic, MinYear)
	if f.Status != "" && !strings.EqualFold(m.Status, f.Status) {
		return false
	}

	if f.Demographic != "" && !strings.EqualFold(m.Demographic, f.Demographic) {
		return false
	}

	if f.MinYear > 0 && m.Year < f.MinYear {
		return false
	}

	return true
}

// Apply returns a slice of manga matching the search and all active filters.
func Apply(items []api.Manga, f Filter) []api.Manga {
	out := make([]api.Manga, 0, len(items))
	for _, item := range items {
		if matches(item, f) {
			out = append(out, item)
		}
	}
	return out
}