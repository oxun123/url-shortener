package handler

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"
	"url-shortener-go/internal/models"
	"url-shortener-go/internal/store"
)

type Handler struct {
	store   *store.Store
	baseUrl string
}

func New(s *store.Store, b string) *Handler {
	return &Handler{
		store:   s,
		baseUrl: b,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /shorten", h.shorten)
	mux.HandleFunc("GET /urls", h.listAll)
	mux.HandleFunc("GET /info/{code}", h.info)
	mux.HandleFunc("GET /{code}", h.redirect)
}

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	Code     string `json:"code"`
	Short    string `json:"short"`
	Original string `json:"original"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) shorten(w http.ResponseWriter, r *http.Request) {
	req := ShortenRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{"invalid JSON"})
		return
	}

	req.URL = strings.TrimSpace(req.URL)
	if req.URL == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{"URL is required"})
		return
	}

	if !strings.HasPrefix(req.URL, "http://") || !strings.HasPrefix(req.URL, "https://") {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{"url must start with http:// or https://"})
		return
	}

	code := generateCode(len(req.URL))
	url := &models.URL{
		Code:      code,
		Original:  req.URL,
		Short:     fmt.Sprintf("%s/%s", h.baseUrl, code),
		Clicks:    0,
		CreatedAt: time.Now(),
	}
	if err := h.store.Save(url); err != nil {
		writeJSON(w, http.StatusConflict, ErrorResponse{err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, ShortenResponse{
		Code:     url.Code,
		Short:    url.Short,
		Original: url.Original,
	})
}

func (h *Handler) listAll(w http.ResponseWriter, r *http.Request) {
	urls := h.store.GetAll()
	writeJSON(w, http.StatusOK, urls)
}

func (h *Handler) info(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	url, err := h.store.GetByCode(code)
	if err != nil {
		writeJSON(w, http.StatusNotFound, ErrorResponse{"url not found"})
		return
	}

	writeJSON(w, http.StatusOK, url)
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	url, err := h.store.GetByCode(code)
	if err != nil {
		writeJSON(w, http.StatusNotFound, ErrorResponse{"url not found"})
		return
	}

	h.store.IncrementClicks(code)
	http.Redirect(w, r, url.Original, http.StatusMovedPermanently)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func generateCode(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}

	for i := range b {
		b[i] = chars[b[i]%byte(len(chars))]
	}

	return string(b)
}
