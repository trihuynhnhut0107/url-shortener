package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"url-shortener/internal/service"
)

type URLHandler struct {
	svc     service.URLService
	baseURL string
}

func NewURLHandler(svc service.URLService, baseURL string) *URLHandler {
	return &URLHandler{svc: svc, baseURL: baseURL}
}

type ShortenRequest struct {
	URL string `json:"url" example:"https://google.com"`
}

type ShortenResponse struct {
	ShortURL string `json:"short_url" example:"http://localhost:8080/abcde1"`
}

// Shorten godoc
// @Summary      Create a shortened URL
// @Description  Takes a long URL and returns a 6-character short code
// @Tags         urls
// @Accept       json
// @Produce      json
// @Param        request body ShortenRequest true "URL to shorten"
// @Success      201  {object}  ShortenResponse
// @Failure      400  {string}  string "Invalid request body"
// @Failure      401  {string}  string "Unauthorized"
// @Router       /shorten [post]
// @Security     ApiKeyAuth
func (h *URLHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Basic protocol normalization
	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		req.URL = "https://" + req.URL
	}

	urlRecord, err := h.svc.ShortenURL(req.URL)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	resp := ShortenResponse{ShortURL: h.baseURL + urlRecord.ShortCode}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// Redirect godoc
// @Summary      Redirect to original URL
// @Description  Takes a short code and redirects the user to the original long URL
// @Tags         urls
// @Param        code path string true "Short code"
// @Success      302
// @Failure      404  {string}  string "URL not found"
// @Router       /{code} [get]
func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	shortCode := strings.TrimPrefix(r.URL.Path, "/")
	if shortCode == "" {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	originalURL, err := h.svc.GetOriginalURL(shortCode)
	if err != nil {
		if errors.Is(err, service.ErrURLNotFound) {
			http.Error(w, "URL not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}
