package store

import (
	"strconv"

	"project-datadex/internal/api"
)

const DefaultPageSize = 12

// PageResult holds the current slice of manga along with page navigation metadata.
type PageResult struct {
	Items       []api.Manga
	Page        int
	PageSize    int
	TotalItems  int
	TotalPages  int
	HasPrevious bool
	HasNext     bool
}

// ParsePage reads a 1-based page number from a query string, defaulting to 1.
func ParsePage(raw string) (int, bool) {
	if raw == "" {
		return 1, true
	}
	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 {
		return 1, false
	}
	return page, true
}

// Paginate slices items for the requested 1-based page and computes navigation flags.
func Paginate(items []api.Manga, page, pageSize int) PageResult {
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}

	totalItems := len(items)
	totalPages := 1
	if totalItems > 0 {
		totalPages = (totalItems + pageSize - 1) / pageSize
	}

	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * pageSize
	if start > totalItems {
		start = totalItems
	}
	end := start + pageSize
	if end > totalItems {
		end = totalItems
	}

	return PageResult{
		Items:       items[start:end],
		Page:        page,
		PageSize:    pageSize,
		TotalItems:  totalItems,
		TotalPages:  totalPages,
		HasPrevious: page > 1,
		HasNext:     page < totalPages,
	}
}
