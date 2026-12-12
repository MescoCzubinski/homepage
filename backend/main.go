package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/MescoCzubinski/homepage/backend/cache"
	"github.com/MescoCzubinski/homepage/backend/features/blog"
	"github.com/MescoCzubinski/homepage/backend/features/github"
	"github.com/MescoCzubinski/homepage/backend/features/health"
	"github.com/MescoCzubinski/homepage/backend/features/page"
	"github.com/MescoCzubinski/homepage/backend/features/profile"
	"github.com/MescoCzubinski/homepage/backend/features/projects"
)

const (
	owner           = "MescoCzubinski"
	shutdownTimeout = 10 * time.Second
	projectsFile    = "projects.json"
	defaultBlogDir  = "features/blog/posts"
)

func main() {
	var err error
	switch {
	case len(os.Args) == 1:
		err = run()
	case len(os.Args) == 2 && os.Args[1] == "refresh":
		err = github.RefreshCmd(context.Background())
	default:
		err = errors.New("usage: api [refresh]")
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type config struct {
	port     string
	blogDir  string
	cacheDir string
	siteURL  string
}

func loadConfig() (config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return config{}, fmt.Errorf("load .env: %w", err)
	}

	cfg := config{
		port:     os.Getenv("PORT"),
		blogDir:  os.Getenv("BLOG_DIR"),
		cacheDir: os.Getenv("CACHE_DIR"),
		siteURL:  strings.TrimSuffix(os.Getenv("SITE_URL"), "/"),
	}

	if cfg.port == "" {
		cfg.port = "8080"
	}

	if cfg.blogDir == "" {
		cfg.blogDir = defaultBlogDir
	}

	if cfg.cacheDir == "" {
		cfg.cacheDir = filepath.Join(os.TempDir(), "homepage")
	}

	if info, err := os.Stat(cfg.blogDir); err != nil || !info.IsDir() {
		return config{}, fmt.Errorf("BLOG_DIR must be a directory, got %q", cfg.blogDir)
	}

	if u, err := url.Parse(cfg.siteURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" {
		return config{}, fmt.Errorf("SITE_URL must be the site's origin, like https://czubinski.dev, got %q", cfg.siteURL)
	}

	if n, err := strconv.Atoi(cfg.port); err != nil || n < 1 || n > 65535 {
		return config{}, fmt.Errorf("PORT must be a number from 1 to 65535, got %q", cfg.port)
	}
	return cfg, nil
}

func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
}

func run() error {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	c, err := cache.New(cfg.cacheDir)
	if err != nil {
		return err
	}

	projectsSvc, err := projects.NewService(c, projectsFile, cfg.siteURL)
	if err != nil {
		return err
	}

	blogSvc, err := blog.NewService(os.DirFS(cfg.blogDir), c, cfg.siteURL)
	if err != nil {
		return err
	}

	githubSvc := github.NewService(c, owner)
	profileSvc := profile.NewService(c)
	pageSvc := page.NewService(c, cfg.siteURL)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		if err := githubSvc.Refresh(ctx); err != nil {
			slog.Warn("refresh failed", "err", err)
		}
	}()

	mux := http.NewServeMux()
	health.RegisterRoutes(mux)
	profile.RegisterRoutes(mux, profileSvc)
	page.RegisterRoutes(mux, pageSvc)
	projects.RegisterRoutes(mux, projectsSvc)
	blog.RegisterRoutes(mux, blogSvc)
	server := newServer(":"+cfg.port, mux)

	adminMux := http.NewServeMux()
	github.RegisterRoutes(adminMux, githubSvc)
	admin := newServer(github.AdminAddr, adminMux)

	serveErr := make(chan error, 2)
	go func() {
		slog.Info("listening", "addr", server.Addr, "posts", len(blogSvc.List()), "projects", projectsSvc.Count())
		serveErr <- server.ListenAndServe()
	}()

	go func() {
		slog.Info("admin listening", "addr", admin.Addr)
		serveErr <- admin.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := errors.Join(server.Shutdown(shutdownCtx), admin.Shutdown(shutdownCtx)); err != nil {
		return fmt.Errorf("shut down: %w", err)
	}

	slog.Info("stopped")
	return nil
}
