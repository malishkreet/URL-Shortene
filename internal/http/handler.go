package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"url-Shortener/internal/service"
	"url-Shortener/internal/storage"
)

type ShortenerHandler struct {
	svcStore *service.Service
}

func NewHandler(svcStore *service.Service) *ShortenerHandler {
	return &ShortenerHandler{svcStore: svcStore}
}

func (handlerS *ShortenerHandler) ServeHTTP(res http.ResponseWriter, req *http.Request) {

	if req.Method == http.MethodPost && req.URL.Path == "/shorten" {
		handlerS.createShortURL(res, req)
		return
	}

	if req.Method == http.MethodGet {
		code := strings.Trim(req.URL.Path, "/")
		if code == "" || strings.Contains(code, "/") {
			formatError(res, http.StatusNotFound, "not found")
			return
		}
		handlerS.getOriginalURL(res, req, code)
		return
	}
	formatJSON(res, http.StatusNotFound, "not found")
}

func (handlerS *ShortenerHandler) createShortURL(res http.ResponseWriter, req *http.Request) {
	var reqS struct {
		URL string `json:"url"`
	}

	if err := json.NewDecoder(req.Body).Decode(&reqS); err != nil {
		formatError(res, http.StatusBadRequest, "invalid json")
		return
	}

	originalUrl := strings.TrimSpace(reqS.URL)
	if !validURL(originalUrl) {
		formatError(res, http.StatusBadRequest, "invalid url")
		return
	}

	code, err := handlerS.svcStore.CreateShortURL(req.Context(), originalUrl)
	if err != nil {
		formatError(res, http.StatusInternalServerError, "internal")
		return
	}
	formatJSON(res, http.StatusOK, map[string]string{
		"short_url": code,
	})
}

func (handlerS *ShortenerHandler) getOriginalURL(res http.ResponseWriter, req *http.Request, code string) {
	originalUrl, err := handlerS.svcStore.GetOriginalURL(req.Context(), code)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			formatError(res, http.StatusNotFound, "not found")
			return
		}
		formatError(res, http.StatusInternalServerError, "internal")
		return
	}
	formatJSON(res, http.StatusOK, map[string]string{
		"original_url": originalUrl,
	})
}

func validURL(text string) bool {
	parsedURL, err := url.ParseRequestURI(text)
	if err != nil {
		return false
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return false
	}
	return parsedURL.Host != ""
}

func formatJSON(res http.ResponseWriter, statusCode int, data any) {
	res.Header().Set("Content-Type", "application/json; charset=utf-8")
	res.WriteHeader(statusCode)
	_ = json.NewEncoder(res).Encode(data)
}

func formatError(res http.ResponseWriter, statusCode int, massage string) {
	formatJSON(res, statusCode, map[string]string{
		"error": massage,
	})
}
