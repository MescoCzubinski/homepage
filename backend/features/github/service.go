package github

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"net/http"

	"github.com/HugoSmits86/nativewebp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"github.com/MescoCzubinski/homepage/backend/cache"
)

const maxImageWidth = 1600

type Service struct {
	repo  *Repo
	owner string
}

func NewService(c *cache.Cache, owner string) *Service {
	return &Service{repo: newRepo(c), owner: owner}
}

func (s *Service) Refresh(ctx context.Context) error {
	sources, err := s.repo.findSources()
	if err != nil {
		return fmt.Errorf("refresh github: %w", err)
	}

	errs := []error{s.refreshReadme(ctx)}
	for _, src := range sources {
		errs = append(errs, s.refreshAbout(ctx, src))
		if src.ImageURL != "" {
			errs = append(errs, s.refreshImage(ctx, src.ImageURL))
		}
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("refresh github: %w", err)
	}
	return nil
}

func (s *Service) refreshReadme(ctx context.Context) error {
	readme, err := s.repo.getReadmeByOwner(ctx, s.owner)
	if err != nil {
		return fmt.Errorf("profile README: %w", err)
	}
	return s.repo.saveReadme(readme)
}

func (s *Service) refreshAbout(ctx context.Context, src cache.Source) error {
	about, err := s.repo.getAboutByRepo(ctx, src.Owner, src.Name)
	if err != nil {
		return err
	}
	return s.repo.saveAbout(src.Owner+"/"+src.Name, about)
}

func (s *Service) refreshImage(ctx context.Context, url string) error {
	cached, err := s.repo.findImageInfoByURL(url)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("image %s: %w", url, err)
	}

	res, err := s.repo.getImageByURL(ctx, url, cached.ETag)
	if err != nil {
		return fmt.Errorf("image %s: %w", url, err)
	}

	if res.status == http.StatusNotModified {
		return nil
	}

	if res.status != http.StatusOK {
		return fmt.Errorf("image %s: status %d", url, res.status)
	}

	webp, err := toWebP(res.data)
	if err != nil {
		return fmt.Errorf("image %s: %w", url, err)
	}

	sum := sha256.Sum256(webp)
	info := cache.ImageInfo{Version: hex.EncodeToString(sum[:8]), ETag: res.etag}
	return s.repo.saveImage(url, info, webp)
}

func toWebP(data []byte) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}

	if w := src.Bounds().Dx(); w > maxImageWidth {
		h := src.Bounds().Dy() * maxImageWidth / w
		dst := image.NewNRGBA(image.Rect(0, 0, maxImageWidth, h))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
		src = dst
	}

	var out bytes.Buffer
	if err := nativewebp.Encode(&out, src, nil); err != nil {
		return nil, fmt.Errorf("encode webp: %w", err)
	}
	return out.Bytes(), nil
}
