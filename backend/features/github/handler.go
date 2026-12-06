package github

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Loopback only, refresh endpoint can't be reached from outside the pod or container
const AdminAddr = "127.0.0.1:8081"

const (
	refreshPath    = "/refresh"
	refreshTimeout = 10 * time.Minute
)

func RegisterRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("POST "+refreshPath, postRefresh(svc))
}

func postRefresh(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := svc.Refresh(r.Context()); err != nil {
			slog.Warn("refresh failed", "err", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		slog.Info("refreshed")
		w.WriteHeader(http.StatusNoContent)
	}
}

func RefreshCmd(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, refreshTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+AdminAddr+refreshPath, nil)
	if err != nil {
		return fmt.Errorf("refresh: %w", err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("refresh: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("refresh: status %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}
