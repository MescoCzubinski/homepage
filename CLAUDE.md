# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Personal site (czubinski.dev): a React SPA in `frontend/` and a Go API in
`backend/`, built and shipped as two separate images (`homepage`,
`homepage-api`). In production the frontend calls `/api/...` on its own
origin; the homelab ingress routes it to the API. Everything else goes to
the frontend image's Bun server (`frontend/server/`), which serves `dist/`
and passes the agent URLs (see "Markdown for agents") to the API at
`API_URL`.

## Commands

`go` and `bun` are not on the host PATH. Use Docker Compose, or on this NixOS
host `nix shell nixpkgs#go` / `nix shell nixpkgs#bun`. nixpkgs' Go is older
than `go.mod`, so set `GOTOOLCHAIN=go1.27.4` to let Go fetch the right one.

```bash
cp backend/.env.example backend/.env
docker compose up                        # frontend on http://localhost:5173, API under air

# backend/
go vet ./... && gofmt -l . && go build ./...
BLOG_DIR=features/blog/posts-dev SITE_URL=http://localhost:5173 go run .  # needs a BLOG_DIR that exists

# frontend/
bun run lint          # oxlint
bun run typecheck     # tsc --noEmit
bun run format:check  # prettier
bun run build
```

CI (`.github/workflows/*-check.yaml`) runs lint, typecheck, format check and
build for the frontend, and vet, gofmt and build for the backend. Neither
side has tests yet. On every push to `main`, `release.yaml` runs
semantic-release: `fix:` releases a patch, `feat:` a minor, other types
nothing. A release tags `vX.Y.Z` and calls `ghcr.yaml`, which pushes both
images to GHCR. Renovate (`renovate.json`) opens security fixes only, plus a
lock file refresh and action bumps, all on the 1st of the month and
automerged; its `fix(deps)` commits release like any other fix.

## Backend architecture

Layout and naming mostly follow the `chatme.sh` project (`MescoCzubinski/chatme.sh`,
`.claude/rules/code-patterns.md` there).

```
main.go                    config, wiring, the `api refresh` command
features/<name>/           one vertical slice per capability
  handler.go               RegisterRoutes (the slice's endpoints) and the HTTP handlers
  service.go               logic, rules, caching, sentinel errors
  repository.go            one data call per function, no interpretation
features/blog/posts        blog content; posts-dev holds the dev image's test posts
common/                    shared sentinel errors, HTTP writers, Markdown setup
cache/                     typed file store in CACHE_DIR, the only data slices share
projects.json              project cards
```

Slices: `blog`, `profile`, `page`, `projects`, `health` (handler only), `github`
(the only code that talks to GitHub; its handler is the admin `POST /refresh`
plus `RefreshCmd` for the `api refresh` command, named like chatme's
`tea.Cmd` handlers).

- **Layers point one way**: handler → service → repository. Handlers hold no
  logic. Repositories return raw results and raw errors (an HTTP status, an
  `fs` error); the service decides what they mean.
- **Naming**: `Service`, `NewService(deps)` and service methods are exported.
  `NewService` builds its repository with `newRepo`. `Repo`, `newRepo` and
  repository methods are never used outside the slice. Repository methods are
  named action + what + by + what. The action is `get` for an external API
  call (`github`: `getReadmeByOwner`, `getAboutByRepo`, `getImageByURL`),
  `find` for reading local data, files or the cache (`projects`:
  `findAboutByRepo`, `findImageByURL`). Writes to the cache are `save` +
  what, with no `By` (`saveAbout`, `saveImage`, `savePosts`).
  Each `handler.go` declares its own endpoints in
  `RegisterRoutes(mux, svc)`; `main` only calls it. Handler functions are
  unexported and named HTTP method + resource: `getBlogPosts`,
  `getBlogPost`, `getProjectImage`, `postRefresh`. Handlers take `svc *Service`; `main` names services `blogSvc`,
  `projectsSvc`, and so on.
- **Slices share data only through `cache/`**, never by importing each
  other or calling each other. Each slice writes its own data and reads the
  others' through its repository: `projects` saves the repo links from
  `projects.json` and `blog` the post list at start; `github` saves the
  README, the About texts and the images; `profile`, `projects` and `page`
  read them. `main` creates the writers before github's first refresh. The
  cache is files in `CACHE_DIR` (default `$TMPDIR/homepage`), written
  atomically (temp file + rename). It may be lost on a restart: start
  writes it again.
- **No database, nothing fetched per request.** The `github` service fetches
  through its repository (`get…`) and stores through it (`save…`), once at
  start and on `api refresh`: the profile README of `MescoCzubinski`, the
  About text of every repo in `projects.json` and every project image,
  scaled to 1600 px and encoded as lossless webp by `common.ToWebP`
  (`nativewebp`, pure Go, because the image is built with `CGO_ENABLED=0`). Images are re-fetched
  with `If-None-Match`. A missing cache entry is `fs.ErrNotExist`; the
  reading service turns it into `ErrUnavailable` or an empty result. A failed
  fetch keeps the old entry.
  `api refresh` POSTs to `/refresh` on a second listener
  bound to `127.0.0.1:8081`, reachable only from inside the container or pod
  (`docker compose exec api ./tmp/api refresh`, `kubectl exec <pod> -- ./api refresh`).
- **Errors**: services return the sentinels `common.ErrInvalid`,
  `ErrNotFound` and `ErrUnavailable`, wrapped with `%w`. `common.WriteError`
  is the only place that maps them to 400/404/503; any other error becomes a
  generic 500. Handlers use `common.WriteResult`,
  `common.IntParam` for query numbers, `common.CacheFor` / `CacheForever`
  for `Cache-Control`, `common.WriteBytes` for raw bodies and
  `common.WriteTextResult` for text with an error (markdown, `llms.txt`,
  the sitemap).
- **Blog**: `*.md` files with YAML front matter (`title`, `date` YYYY-MM-DD,
  `summary`) in `BLOG_DIR` (`features/blog/posts` in production; `features/blog/posts-dev`,
  which has 15 test posts, in the dev image). All posts are rendered once at
  start. A post with bad front matter or a relative image missing from
  `assets/` stops the server on purpose. PNG and JPEG images a post uses are
  converted to webp at start, kept in memory and served under their name
  with `.webp`; GIF, SVG and webp files are served as they are.
  `GET /api/blog` requires both `page` and `size`.
- **Blog paging contract**: page 1 returns `size` posts; page n > 1 starts at
  `(n-1)*size + 3`. The extra 3 posts on page 1 are the next page's first
  column, which peeks in at the edge of the frontend's honeycomb. The
  frontend asks for `perPage + 3` on page 1 (`apiPageSize` in
  `screens/Blog/BlogGrid.tsx`). Change both sides together.
- **Markdown** goes through `common.NewMarkdown`, which leaves raw HTML out.
  The frontend relies on that to insert the HTML
  (`components/HtmlContent.tsx`). Never enable goldmark's unsafe HTML.
- `projects.json` (read once at start) lists the project cards. Unknown fields
  are rejected. `image_url` must be on GitHub and requires `image_alt`. The
  image URL carries the webp's version (a hash of its bytes), so images are
  cached as immutable.
- `page` (`GET /api/pages`) answers the frontend's first request: which
  pages (`projects`, `home`, `blog`) have content; it also builds
  `llms.txt` and the sitemap from the cached sources and post list. `profile`
  (`GET /api/profile`) turns the cached README into sections; a README not
  fetched yet is not an error, it sends none.

## Markdown for agents

Browsers get the SPA; LLM agents get markdown. No User-Agent sniffing: an
agent finds the markdown through `/llms.txt`, a `.md` URL or an
`Accept: text/markdown` header on a page URL. `frontend/server/apiPathOf.ts`
maps public paths to the API, and both the Bun server and the Vite dev proxy
use it (the dev proxy ignores `Accept`):

| Public path                                            | API path                                                            |
| ------------------------------------------------------ | ------------------------------------------------------------------- |
| `/llms.txt`, `/sitemap.xml`                            | `/api/llms.txt`, `/api/sitemap.xml` (`page`)                        |
| `/index.md`, or `/` with `Accept: text/markdown`       | `/api/profile.md`                                                   |
| `/projects.md`, `/blog.md` (or the page with `Accept`) | `/api/projects.md`, `/api/blog.md`                                  |
| `/blog/<slug>.md` (or the page with `Accept`)          | `/api/blog/<slug>.md`: the post file with image links made absolute |

Page URLs answer with `Vary: Accept`. The backend writes absolute links from
`SITE_URL` (required: `http://localhost:5173` in `backend/.env`,
`https://czubinski.dev` in production) and links the public `.md` paths
above, so change both sides together. `robots.txt` is static in
`frontend/public/`: it blocks AI training crawlers and lets the rest in.

## Frontend architecture

React 19 + TanStack Query + Tailwind 4, Vite, Bun. No router: `App.tsx`
renders the pages side by side (desktop, horizontal scroll-snap) or stacked
(phones, home first). The URL follows the page on screen through
`history.replaceState`. The blog keeps its own path (`/blog/<slug>`) in a
module-level store in `screens/Blog/useBlogRoute.ts`, so going back to the blog
reopens the same post.

`index.html` loads the Umami tracker from the homelab (`stats.czubinski.dev`,
website `homepage`). It counts only on `czubinski.dev` (`data-domains`), so
local dev sends nothing, and it records each `replaceState` as a page view.

- `lib/api.ts` is the only API client; screens read through `useQuery` /
  `useSuspenseQuery` wrapped in `components/QueryBoundary.tsx`. Names follow
  the backend: fetchers are named like its handlers (`getBlogPosts`,
  `getBlogPost`, `getProfile`), types like its types with the slice as
  prefix (`blog.Post` → `BlogPost`, `projects.Picture` → `ProjectPicture`).
  A blog entry is a "post" on both sides.
- A screen owns what only it uses (`screens/<Screen>/`). Generic code
  lives outside screens: components in `components/`, hooks in `hooks/`
  (`useSwipe`, `useMediaQuery`, `useTextMeasure`), pure functions in
  `utils/`, one per file named after it (`hexagonCorners`, `wrapLines`,
  `formatDate`, `onPlainClick`). `hexagonCorners` draws both the page
  background and the blog cells. Hooks tied to one screen stay there
  (`useBlogRoute`).
  Large components get their own file; small helper components may share
  one (`components/Arrow.tsx`, `TechIcon.tsx`). Layout: `Header` (desktop
  page navigation), `Footer` (copyright and social links), `Background`;
  phones navigate with `PageArrowLink`. `Pager` (◀ n of m ▶) serves both
  blog pages and the project stack. Brand icons are `.svg` files in
  `assets/icons/`, drawn by `LinkIcon` as a CSS mask so they take the text
  color.
- Design values live in `src/styles/tokens.css` as CSS custom properties.
  Blog geometry is shared between CSS and TS: `--blog-cell-width` and
  `--blog-strip-inset` are registered `<length>` properties so
  `BlogGrid` can read them in px. The 0.75 column step appears in both
  `tokens.css` and `screens/Blog/hexagon.ts`.
- Profile icons are Simple Icons slugs from the backend. `TechIcon` lazy-loads
  `Si<Slug>` from `@icons-pack/react-simple-icons`, one chunk per icon, so
  there is no icon list to maintain. `Home` loads `TechIcon.tsx` itself with
  `React.lazy`: its glob of every icon loader is ~600 kB and must stay out of
  the main bundle.
- `server/` is not app code: the production Bun server and the path map it
  shares with `vite.config.ts`. `API_URL` defaults to
  `http://homepage-backend:8080` (the homelab Service) in the prod image.
- Backend env vars that differ between machines (`PORT`, `SITE_URL`) live in
  `backend/.env` (from `backend/.env.example`) and the homelab Helm values in
  production, never in `backend/Dockerfile`. The dev stage sets only the
  paths fixed by the image (`BLOG_DIR`, `CACHE_DIR`).
- The site is light-only on purpose (`color-scheme: only light`,
  `darkreader-lock` in `index.html`).

## Conventions

- Almost no comments, each one plain line. The codebase keeps two (safe
  HTML in `HtmlContent.tsx`, the loopback admin address in
  `features/github/handler.go`). Say it with names instead: units go in constant
  names (`STALE_TIME_MS`, `maxDownloadBytes`).
- Go spacing: a blank line after every closing `}` of a block or composite
  literal when another statement follows. Two exceptions stay attached: a
  `defer` cleaning up what was just checked, and the final `return` right
  after an `if` that itself returns (`if err != nil { return … }` then
  `return n, nil`). See `features/blog/handler.go`.
