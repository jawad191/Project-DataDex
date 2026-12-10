package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// FavoritesStore persists favorite manga IDs in a JSON file.
type FavoritesStore struct {
	mu   sync.Mutex
	path string
	favs map[string]bool
}

// NewFavorites loads existing favorites from path (e.g., "data/favorites.json").
func NewFavorites(path string) (*FavoritesStore, error) {
	fs := &FavoritesStore{
		path: path,
		favs: make(map[string]bool),
	}

	if err := fs.load(); err != nil {
		return nil, err
	}
	return fs, nil
}

func (fs *FavoritesStore) load() error {
	raw, err := os.ReadFile(fs.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read favorites: %w", err)
	}
	if len(raw) == 0 {
		return nil
	}

	var ids []string
	if err := json.Unmarshal(raw, &ids); err != nil {
		return fmt.Errorf("decode favorites: %w", err)
	}

	for _, id := range ids {
		if id != "" {
			fs.favs[id] = true
		}
	}
	return nil
}

func (fs *FavoritesStore) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(fs.path), 0o755); err != nil {
		return fmt.Errorf("create favorites dir: %w", err)
	}

	ids := make([]string, 0, len(fs.favs))
	for id, active := range fs.favs {
		if active {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)

	data, err := json.MarshalIndent(ids, "", "  ")
	if err != nil {
		return fmt.Errorf("encode favorites: %w", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile(fs.path, data, 0o644); err != nil {
		return fmt.Errorf("write favorites: %w", err)
	}
	return nil
}

// Toggle adds or removes id in favorites and saves to disk.
func (fs *FavoritesStore) Toggle(id string) (bool, error) {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	next := !fs.favs[id]
	if next {
		fs.favs[id] = true
	} else {
		delete(fs.favs, id)
	}

	if err := fs.saveLocked(); err != nil {
		return false, err
	}
	return next, nil
}

// IsFavorite reports whether id is currently saved as a favorite.
func (fs *FavoritesStore) IsFavorite(id string) bool {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	return fs.favs[id]
}

// IDs returns a sorted slice of all favorited manga IDs.
func (fs *FavoritesStore) IDs() []string {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	out := make([]string, 0, len(fs.favs))
	for id, active := range fs.favs {
		if active {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}