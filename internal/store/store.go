package store

import (
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"

	"project-datadex/internal/api"
)

const cacheDuration = 10 * time.Minute

type Store struct {
	mu       sync.Mutex
	items    []api.Manga
	cachedAt time.Time
	ready    bool
}

func New() *Store {
	return &Store{}
}

func (s *Store) GetMangaCollection() ([]api.Manga, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ready && time.Since(s.cachedAt) < cacheDuration {
		out := make([]api.Manga, len(s.items))
		copy(out, s.items)
		return out, nil
	}

	params := url.Values{}
	params.Set("limit", "100")
	params.Add("includes[]", "cover_art")
	params.Add("includes[]", "author")

	endpoint := api.BaseURL() + "/manga?" + params.Encode()
	var resp api.MangaListResponse
	if err := api.ReadJSON(endpoint, &resp); err != nil {
		log.Printf("store: manga list fetch failed: %v", err)
		if s.ready {
			out := make([]api.Manga, len(s.items))
			copy(out, s.items)
			return out, nil
		}
		return nil, fmt.Errorf("manga unavailable: %w", err)
	}

	normalized := make([]api.Manga, 0, len(resp.Data))
	for _, raw := range resp.Data {
		normalized = append(normalized, ToManga(raw))
	}

	s.items = make([]api.Manga, len(normalized))
	copy(s.items, normalized)
	s.cachedAt = time.Now()
	s.ready = true

	return normalized, nil
}

func ToManga(raw api.MangaData) api.Manga {
	title := pickText(raw.Attributes.Title, "en", "fr")
	if title == "" {
		for _, alt := range raw.Attributes.AltTitles {
			if candidate := pickText(alt, "en", "fr"); candidate != "" {
				title = candidate
				break
			}
		}
	}
	if title == "" {
		title = "Untitled"
	}

	description := pickText(raw.Attributes.Description, "en", "fr")

	author := "Unknown Author"
	var coverFile string
	for _, rel := range raw.Relationships {
		switch rel.Type {
		case "author":
			if name, ok := rel.Attributes["name"].(string); ok && name != "" {
				author = name
			}
		case "cover_art":
			if file, ok := rel.Attributes["fileName"].(string); ok && file != "" {
				coverFile = file
			}
		}
	}

	var coverURL string
	if coverFile != "" {
		coverURL = fmt.Sprintf("https://uploads.mangadex.org/covers/%s/%s", raw.ID, coverFile)
	}

	demographic := raw.Attributes.PublicationDemographic
	if demographic == "" {
		demographic = "unspecified"
	}

	status := raw.Attributes.Status
	if status == "" {
		status = "unknown"
	}

	tags := make([]string, 0, len(raw.Attributes.Tags))
	for _, tag := range raw.Attributes.Tags {
		if label := pickText(tag.Attributes.Name, "en"); label != "" {
			tags = append(tags, label)
		}
	}

	return api.Manga{
		ID:          raw.ID,
		Title:       title,
		Author:      author,
		Description: description,
		Status:      status,
		Demographic: demographic,
		Year:        raw.Attributes.Year,
		CoverURL:    coverURL,
		Tags:        tags,
	}
}

func pickText(values map[string]string, preferred ...string) string {
	for _, lang := range preferred {
		if text, ok := values[lang]; ok && text != "" {
			return text
		}
	}
	for _, text := range values {
		if text != "" {
			return text
		}
	}
	return ""
}
