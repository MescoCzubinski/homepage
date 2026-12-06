package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const (
	sourcesFile   = "sources.json"
	postCountFile = "post-count"
	readmeFile    = "readme.md"
	aboutsDir     = "abouts"
	imagesDir     = "images"
)

type Source struct {
	Owner    string `json:"owner"`
	Name     string `json:"name"`
	ImageURL string `json:"imageUrl"`
}

type ImageInfo struct {
	Version string `json:"version"`
	ETag    string `json:"etag"`
}

type Cache struct {
	dir string
}

func New(dir string) (*Cache, error) {
	for _, sub := range []string{aboutsDir, imagesDir} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o700); err != nil {
			return nil, fmt.Errorf("create cache: %w", err)
		}
	}

	return &Cache{dir: dir}, nil
}

func (c *Cache) SaveSources(sources []Source) error {
	data, err := json.Marshal(sources)
	if err != nil {
		return err
	}
	return c.write(sourcesFile, data)
}

func (c *Cache) Sources() ([]Source, error) {
	var sources []Source
	if err := c.readJSON(sourcesFile, &sources); err != nil {
		return nil, err
	}
	return sources, nil
}

func (c *Cache) SavePostCount(n int) error {
	return c.write(postCountFile, []byte(strconv.Itoa(n)))
}

func (c *Cache) PostCount() (int, error) {
	data, err := c.read(postCountFile)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(string(data))
}

func (c *Cache) SaveReadme(readme []byte) error {
	return c.write(readmeFile, readme)
}

func (c *Cache) Readme() ([]byte, error) {
	return c.read(readmeFile)
}

func (c *Cache) SaveAbout(repo, about string) error {
	return c.write(aboutPath(repo), []byte(about))
}

func (c *Cache) About(repo string) (string, error) {
	data, err := c.read(aboutPath(repo))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (c *Cache) SaveImage(url string, info ImageInfo, webp []byte) error {
	if err := c.write(imageDataPath(info.Version), webp); err != nil {
		return err
	}

	data, err := json.Marshal(info)
	if err != nil {
		return err
	}
	return c.write(imageInfoPath(url), data)
}

func (c *Cache) ImageInfo(url string) (ImageInfo, error) {
	var info ImageInfo
	if err := c.readJSON(imageInfoPath(url), &info); err != nil {
		return ImageInfo{}, err
	}
	return info, nil
}

func (c *Cache) Image(url string) ([]byte, error) {
	info, err := c.ImageInfo(url)
	if err != nil {
		return nil, err
	}
	return c.read(imageDataPath(info.Version))
}

func (c *Cache) read(name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(c.dir, name))
}

func (c *Cache) readJSON(name string, v any) error {
	data, err := c.read(name)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func (c *Cache) write(name string, data []byte) error {
	tmp, err := os.CreateTemp(c.dir, ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(c.dir, name))
}

func aboutPath(repo string) string {
	return filepath.Join(aboutsDir, key(repo))
}

func imageInfoPath(url string) string {
	return filepath.Join(imagesDir, key(url)+".json")
}

func imageDataPath(version string) string {
	return filepath.Join(imagesDir, version+".webp")
}

func key(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:16])
}
