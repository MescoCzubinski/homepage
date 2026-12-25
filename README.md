# czubinski.dev

My personal website: a home page built around my GitHub profile (profile and projects README.md), a stack of project cards and a blog. A React app in `frontend/` talks to a small Go API in `backend/`. The API reads the blog from Markdown files and fetches everything else from GitHub once, when it starts.

🔗 [czubinski.dev](https://czubinski.dev)

![Home page with the profile README](docs/home.png)

## Features

- **Pages** – projects, home and blog sit side by side on desktop. The URL follows the page on screen. A page with no content (no projects, no posts) is left out.
- **Home** – the profile README of [`MescoCzubinski/MescoCzubinski`](https://github.com/MescoCzubinski/MescoCzubinski), split into sections at its headings. Technology badges from [Simple Icons](https://simpleicons.org) become icons.
- **Projects** – a stack of cards, one per project in `backend/projects.json`. Flip through them with the arrows or by swiping.
- **Blog** – posts as a honeycomb of hexagons. The first column of the next page peeks in at the edge.

![Project cards](docs/projects.png)

![Blog posts as a honeycomb](docs/blog.png)

## Content

### Projects

`backend/projects.json` is a list of cards:

```json
{
  "name": "Meetly - interests sharing",
  "repo_url": "https://github.com/MescoCzubinski/Meetly",
  "preview_url": "https://meetly.czubinski.dev",
  "description": "Optional, overrides the repository's About text.",
  "image_url": "https://github.com/MescoCzubinski/Meetly/blob/main/docs/room.png",
  "image_alt": "Open session page with interests graph"
}
```

`name` and `repo_url` are required. Without a `description` the card uses the repository's "About" text from GitHub, or none when GitHub can't be reached. `image_url` is a file on GitHub (a `github.com/.../blob/...` page, a `raw.githubusercontent.com` URL or an uploaded `github.com/user-attachments/...` image) and requires `image_alt`. The backend scales the picture down to 1600 px wide and stores it as webp.

### Blog posts

Posts are Markdown files in `backend/features/blog/posts/`. The file name is the post's address. Images go in `assets/` next to them:

```markdown
---
title: "A post: with a colon needs quotes"
date: 2026-12-05
summary: One sentence for the list.
---

The post in Markdown, with an image: ![Alt text](assets/photo.webp)
```

PNG and JPEG images are converted to webp when the backend starts. Raw HTML in a post is left out. A post with bad front matter or a missing image stops the backend at start, so a broken post never ships. The dev image reads `backend/features/blog/posts-dev/` instead, which holds 15 test posts.

### Refreshing from GitHub

The profile README, the project descriptions and the pictures are fetched once at start: one API request for the profile and one per project, plus one download per picture. They are saved as files in `CACHE_DIR`, which may be lost on a restart, since start fetches them again. A failed fetch keeps the old data. To fetch them again without a restart:

```sh
kubectl exec <pod> -- ./api refresh          # production
docker compose exec api ./tmp/api refresh    # development
```

## API

| Endpoint                                                          | Returns                                                    |
| ----------------------------------------------------------------- | ---------------------------------------------------------- |
| `GET /api/pages`                                                  | Which pages have content: `projects`, `home`, `blog`.      |
| `GET /api/profile`                                                | The profile README as sections.                            |
| `GET /api/projects`                                               | The project cards.                                         |
| `GET /api/projects/{owner}/{repo}/image`                          | A card's picture, cached as immutable.                     |
| `GET /api/blog?page=&size=`                                       | One page of post summaries and the total count.            |
| `GET /api/blog/{slug}`                                            | One post rendered to HTML.                                 |
| `GET /api/blog/assets/{file}`                                     | An image from a post.                                      |
| `GET /api/blog/{slug}.md`                                         | One post as Markdown.                                      |
| `GET /api/profile.md`, `GET /api/projects.md`, `GET /api/blog.md` | The home page, the projects and the post list as Markdown. |
| `GET /api/llms.txt`, `GET /api/sitemap.xml`                       | The index for LLM agents and the sitemap.                  |
| `GET /api/health`                                                 | `{"status": "ok"}` while the server runs.                  |

## File structure

- `backend/` – Go API, one folder per feature. Features don't call each other; they share data only through the cache.
  - `main.go` – config, wiring and the `api refresh` command.
  - `cache/` – the file store the features share: project links, post count, README, About texts and webp images.
  - `common/` – shared errors, HTTP helpers and the Markdown setup.
  - `features/<name>/` – `handler.go` (routes), `service.go` (logic) and `repository.go` (data) of `blog`, `profile`, `page`, `projects`, `github` and `health`.
  - `features/github/` – the only code that talks to GitHub. It fetches the README, About texts and images and saves them to the cache.
  - `projects.json` – the project cards.
- `frontend/` – React 19 app built with Vite, Tailwind CSS 4 and [TanStack Query](https://tanstack.com/query).
  - `server/` – the production Bun server: static files, and the agent URLs passed to the API.
  - `src/App.tsx` – the pages side by side and the URL that follows them.
  - `src/screens/` – `Home`, `Projects` and `Blog`.
  - `src/components/` – layout (`Header`, `Footer`, `Background`) and shared pieces such as `Pager` and `QueryBoundary`.
  - `src/lib/api.ts` – the API client.
  - `src/styles/tokens.css` – design values as CSS custom properties.

## Usage

### Docker Compose

```sh
docker compose up
```

The frontend runs on http://localhost:5173 and proxies `/api` to the backend. The backend runs under [air](https://github.com/air-verse/air), which rebuilds and restarts it when its code, posts or `projects.json` change.

| Variable    | Used by  | Description                                                             |
| ----------- | -------- | ----------------------------------------------------------------------- |
| `PORT`      | backend  | Port of the API, `8080` by default.                                     |
| `BLOG_DIR`  | backend  | Folder with the posts, `features/blog/posts` by default.                |
| `CACHE_DIR` | backend  | Writable folder for the cache, `$TMPDIR/homepage` by default.           |
| `SITE_URL`  | backend  | The site's origin for absolute links, required.                         |
| `API_URL`   | frontend | Where the dev server and the Bun server send `/api` and the agent URLs. |

The dev image sets `BLOG_DIR` and `CACHE_DIR`. Docker Compose reads the backend's other variables from `backend/.env`: copy `backend/.env.example` to `backend/.env` first. In production the homelab Helm values set `SITE_URL`.

### Production

Every `feat:` or `fix:` commit on `main` releases a new version through semantic-release, which builds two images and pushes them to GHCR: `homepage` (the built frontend, served by a small Bun server on port 3000) and `homepage-api` (the API on port 8080). The frontend calls `/api/...` on its own origin, so the ingress in front of them routes `/api` to the API.

### For crawlers and LLM agents

- `/robots.txt` lets search engines and on-demand agents in, blocks AI training crawlers and points to `/sitemap.xml`.
- `/llms.txt` lists the pages and every post as Markdown links.
- Every page has a Markdown version: `/index.md`, `/projects.md`, `/blog.md`, `/blog/<slug>.md`. The page URLs return the same Markdown when the request sends `Accept: text/markdown`.

### Checks

CI runs these on every push to `main` and every pull request:

```sh
cd backend
go vet ./... && gofmt -l . && go build ./...

cd ../frontend
bun run lint && bun run typecheck && bun run format:check && bun run build
```

## Contact

- [czubinski.dev](https://czubinski.dev)
- [mieszkoczubinski@gmail.com](mailto:mieszkoczubinski@gmail.com)
- [LinkedIn](https://www.linkedin.com/in/mieszko-czubinski/)
- [GitHub](https://github.com/MescoCzubinski)
