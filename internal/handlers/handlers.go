package handlers

import (
	"bytes"
	"errors"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"project-datadex/internal/api"
	"project-datadex/internal/store"
)

type Handler struct {
	store     *store.Store
	favorites *store.FavoritesStore
	tmpl      *template.Template
}

func New(st *store.Store, favs *store.FavoritesStore, templatesDir string) (*Handler, error) {
	tmpl := template.New("datadex")
	var files []string

	err := filepath.WalkDir(templatesDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".html") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if len(files) == 0 {
		return nil, errors.New("no template files found in " + templatesDir)
	}

	if _, err := tmpl.ParseFiles(files...); err != nil {
		return nil, err
	}

	return &Handler{
		store:     st,
		favorites: favs,
		tmpl:      tmpl,
	}, nil
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.Home)
	mux.HandleFunc("GET /manga/{id}", h.MangaDetail)
	mux.HandleFunc("POST /favorites/toggle", h.ToggleFavorite)
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	mangaList, err := h.store.GetMangaCollection()
	if err != nil {
		log.Println("home error:", err)
		http.Error(w, "Could not load manga", http.StatusBadGateway)
		return
	}

	query := r.URL.Query()
	filter, ok := store.ParseFilter(
		query.Get("q"),
		query.Get("status"),
		query.Get("demographic"),
		query.Get("year"),
	)
	if !ok {
		http.Error(w, "Bad year", http.StatusBadRequest)
		return
	}

	page, ok := store.ParsePage(query.Get("page"))
	if !ok {
		http.Error(w, "Bad page", http.StatusBadRequest)
		return
	}

	filtered := store.Apply(mangaList, filter)
	paged := store.Paginate(filtered, page, store.DefaultPageSize)

	favIDs := make(map[string]bool)
	for _, id := range h.favorites.IDs() {
		favIDs[id] = true
	}

	prevPage := paged.Page - 1
	if prevPage < 1 {
		prevPage = 1
	}
	nextPage := paged.Page + 1

	data := map[string]any{
		"Items":       paged.Items,
		"Filter":      filter,
		"Query":       query.Get("q"),
		"Status":      query.Get("status"),
		"Demographic": query.Get("demographic"),
		"Year":        query.Get("year"),
		"Page":        paged.Page,
		"PrevPage":    prevPage,
		"NextPage":    nextPage,
		"TotalPages":  paged.TotalPages,
		"TotalItems":  paged.TotalItems,
		"HasPrevious": paged.HasPrevious,
		"HasNext":     paged.HasNext,
		"FavIDs":      favIDs,
	}

	h.renderPage(w, "home.html", data)
}

func (h *Handler) MangaDetail(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.NotFound(w, r)
		return
	}

	var resp api.MangaSingleResponse
	detailURL := api.BaseURL() + "/manga/" + id + "?includes[]=cover_art&includes[]=author"
	if err := api.ReadJSON(detailURL, &resp); err != nil {
		if errors.Is(err, api.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Could not load manga detail", http.StatusBadGateway)
		return
	}

	var feed api.ChapterListResponse
	feedURL := api.BaseURL() + "/manga/" + id + "/feed?limit=25&order[chapter]=desc"
	_ = api.ReadJSON(feedURL, &feed)
	manga := store.ToManga(resp.Data)

	title := ""
	if resp.Data.Attributes.Title != nil {
		title = resp.Data.Attributes.Title["en"]
		if title == "" {
			for _, value := range resp.Data.Attributes.Title {
				title = value
				break
			}
		}
	}

	data := map[string]any{
		"ID":         resp.Data.ID,
		"Title":      title,
		"Status":     resp.Data.Attributes.Status,
		"Year":       resp.Data.Attributes.Year,
		"CoverURL":   manga.CoverURL,
		"Chapters":   feed.Data,
		"IsFavorite": h.favorites.IsFavorite(id),
	}

	h.renderPage(w, "detail.html", data)
}

func (h *Handler) ToggleFavorite(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.FormValue("id"))
	if id == "" {
		http.Error(w, "Missing id", http.StatusBadRequest)
		return
	}

	if _, err := h.favorites.Toggle(id); err != nil {
		http.Error(w, "Could not save favorite", http.StatusInternalServerError)
		return
	}

	redirectTo := r.FormValue("redirect")
	if redirectTo == "" || !strings.HasPrefix(redirectTo, "/") {
		redirectTo = "/"
	}
	http.Redirect(w, r, redirectTo, http.StatusSeeOther)
}

func (h *Handler) renderPage(w http.ResponseWriter, pageFile string, data map[string]any) {
	var buf bytes.Buffer

	data["PageName"] = pageFile

	entry := "layout.html"
	if h.tmpl.Lookup(entry) == nil {
		entry = pageFile
	}

	if err := h.tmpl.ExecuteTemplate(&buf, entry, data); err != nil {
		log.Println("template error:", err)
		http.Error(w, "Render error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}
func (h *Handler) Cover(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	file := r.PathValue("file")
	url := "https://uploads.mangadex.org/covers/" + id + "/" + file
	resp, err := http.Get(url)
	if err != nil {
		http.Error(w, "Could not load cover", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	io.Copy(w, resp.Body)
}
