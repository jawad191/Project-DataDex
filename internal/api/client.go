package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

// ErrNotFound means the requested resource was not found on the API.
var ErrNotFound = errors.New("resource not found")

// MangaListResponse wraps the list returned by GET /manga.
type MangaListResponse struct {
	Data []MangaData `json:"data"`
}

// MangaSingleResponse wraps a single manga returned by GET /manga/{id}.
type MangaSingleResponse struct {
	Data MangaData `json:"data"`
}

// ChapterListResponse wraps chapters returned by GET /manga/{id}/feed.
type ChapterListResponse struct {
	Data []ChapterData `json:"data"`
}

// MangaData is the raw item shape coming from MangaDex.
type MangaData struct {
	ID            string          `json:"id"`
	Attributes    MangaAttributes `json:"attributes"`
	Relationships []Relationship  `json:"relationships"`
}

// MangaAttributes holds the main fields of a MangaDex entry.
type MangaAttributes struct {
	Title                  map[string]string   `json:"title"`
	AltTitles              []map[string]string `json:"altTitles"`
	Description            map[string]string   `json:"description"`
	Status                 string              `json:"status"`
	Year                   int                 `json:"year"`
	PublicationDemographic string              `json:"publicationDemographic"`
	Tags                   []MangaTag          `json:"tags"`
}

// MangaTag represents a tag entry inside attributes.tags.
type MangaTag struct {
	Attributes struct {
		Name map[string]string `json:"name"`
	} `json:"attributes"`
}

// Relationship represents linked data such as an author or cover image.
type Relationship struct {
	Type       string         `json:"type"`
	Attributes map[string]any `json:"attributes"`
}

// ChapterData represents one chapter entry from /feed.
type ChapterData struct {
	ID         string `json:"id"`
	Attributes struct {
		Volume             string `json:"volume"`
		Chapter            string `json:"chapter"`
		Title              string `json:"title"`
		TranslatedLanguage string `json:"translatedLanguage"`
		PublishAt          string `json:"publishAt"`
	} `json:"attributes"`
}

// Manga is the simplified struct used across the rest of the app.
type Manga struct {
	ID          string
	Title       string
	Author      string
	Description string
	Status      string
	Demographic string
	Year        int
	CoverURL    string
	Tags        []string
}

var client = &http.Client{
	Timeout: 8 * time.Second,
}

// BaseURL reads API_BASE from the environment or defaults to MangaDex.
func BaseURL() string {
	if base := os.Getenv("API_BASE"); base != "" {
		return base
	}
	return "https://api.mangadex.org"
}

// ReadJSON sends a GET request to url, verifies the status code, and decodes JSON into target.
func ReadJSON(url string, target any) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("request creation failed: %w", err)
	}
	req.Header.Set("User-Agent", "Project-DataDex/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("api call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("invalid json: %w", err)
	}

	return nil
}