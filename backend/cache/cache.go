package cache

import (
	"fmt"
	"os"
	"path/filepath"
)

const readmeFile = "readme.md"

type Cache struct {
	dir string
}

func New(dir string) (*Cache, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create cache: %w", err)
	}

	return &Cache{dir: dir}, nil
}

func (c *Cache) SaveReadme(readme []byte) error {
	return c.write(readmeFile, readme)
}

func (c *Cache) Readme() ([]byte, error) {
	return c.read(readmeFile)
}

func (c *Cache) read(name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(c.dir, name))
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
