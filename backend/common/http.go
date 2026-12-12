package common

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

func IntParam(r *http.Request, name string) (int, error) {
	raw := r.URL.Query().Get(name)
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s %q: %w", name, raw, ErrInvalid)
	}
	return n, nil
}

const MarkdownType = "text/markdown; charset=utf-8"

func CacheFor(w http.ResponseWriter, maxAge time.Duration) {
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", int(maxAge.Seconds())))
}

func CacheForever(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
}

func WriteBytes(w http.ResponseWriter, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if _, err := w.Write(data); err != nil {
		slog.Warn("write response", "err", err)
	}
}

func WriteResult(w http.ResponseWriter, v any, err error) {
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, v)
}

func WriteTextResult(w http.ResponseWriter, contentType, text string, err error) {
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteBytes(w, contentType, []byte(text))
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "err", err)
	}
}

func WriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalid):
		WriteJSON(w, http.StatusBadRequest, errorBody{ErrInvalid.Error()})
	case errors.Is(err, ErrNotFound):
		WriteJSON(w, http.StatusNotFound, errorBody{ErrNotFound.Error()})
	case errors.Is(err, ErrUnavailable):
		WriteJSON(w, http.StatusServiceUnavailable, errorBody{ErrUnavailable.Error()})
	default:
		slog.Error("unexpected error", "err", err)
		WriteJSON(w, http.StatusInternalServerError, errorBody{"internal error"})
	}
}

type errorBody struct {
	Error string `json:"error"`
}
