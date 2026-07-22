# Tartan Truth

A small, self-contained **Go + Gin** web server that serves a single, fully
server-rendered static page documenting the handicap dispute at The Club at
Tartan Fields MGA. The entire site (HTML, CSS, favicon, and SEO files) is
compiled into the binary via `go:embed`, so deployment is a single artifact with
no runtime file dependencies.

## Why server-rendered?

The original site is a client-rendered React SPA — the HTML `<body>` is an empty
`<div id="root">` and all content is injected by JavaScript. That is poor for
SEO: crawlers and social-media unfurlers that don't execute JS see no content.

This replica renders **all content directly in the HTML source**, which is the
single biggest SEO win available. On top of that it ships:

- Complete `<meta>` tags: title, description, keywords, author, robots.
- Canonical URL (`https://tartanfieldsgolf.com/`).
- Open Graph + Twitter Card tags for rich social previews.
- JSON-LD structured data: `NewsArticle` + `FAQPage` (rich-result eligible).
- Semantic HTML5 (`<article>`, `<section>`, `<time>`, single `<h1>`, ordered
  heading hierarchy) with a skip link and visible focus states for a11y.
- `sitemap.xml` and `robots.txt`.
- `gzip` compression, long-lived immutable caching for static assets, a tight
  Content-Security-Policy, and standard security headers.
- Mobile-responsive, print-friendly ("dossier") stylesheet.

## Run

```bash
go run .
# then open http://localhost:8080
```

Configuration via environment variables:

| Var        | Default | Purpose                              |
| ---------- | ------- | ------------------------------------ |
| `PORT`     | `8080`  | Listen port                          |
| `GIN_MODE` | release | Set to `debug` for verbose Gin logs  |

## Build

```bash
go build -o tartan-truth .
./tartan-truth
```

## Docker

```bash
docker build -t tartan-truth .
docker run --rm -p 8080:8080 tartan-truth
```

## Routes

| Route              | Description                                  |
| ------------------ | -------------------------------------------- |
| `GET /`            | The page (server-rendered HTML)              |
| `GET /styles.css`  | Stylesheet (immutable cache)                 |
| `GET /favicon.svg` | Favicon                                      |
| `GET /robots.txt`  | Robots directives                            |
| `GET /sitemap.xml` | XML sitemap                                  |
| `GET /site.webmanifest` | PWA manifest                            |
| `GET /healthz`     | Liveness probe (`ok`)                        |
| `*`                | Styled 404 with correct status code          |

## Layout

```
.
├── main.go            # Gin server (embeds web/ and serves it)
├── web/
│   ├── index.html     # the page
│   ├── styles.css     # design system
│   ├── 404.html
│   ├── robots.txt
│   ├── sitemap.xml
│   ├── site.webmanifest
│   └── favicon.svg
├── Dockerfile
└── go.mod
```
