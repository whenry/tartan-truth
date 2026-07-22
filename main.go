// Command tartan-truth is a small, self-contained Gin web server that serves a
// single, fully server-rendered static page. The whole site (HTML, CSS, and SEO
// files) is compiled into the binary via go:embed, so deployment is a single
// artifact with no runtime file dependencies.
package main

import (
	"context"
	"embed"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

//go:embed web
var webFS embed.FS

// canonicalHost is the public origin the site is served from. It is used to
// build the sitemap and to enforce a single canonical host for SEO.
const canonicalHost = "https://tartanfieldsgolf.com"

// mustRead loads an embedded file at startup; a missing asset is a build error,
// so failing fast here is preferable to serving a broken page.
func mustRead(name string) []byte {
	b, err := webFS.ReadFile(name)
	if err != nil {
		log.Fatalf("embed: reading %s: %v", name, err)
	}
	return b
}

// staticAsset returns a handler that serves a fixed byte slice with an explicit
// content type and Cache-Control policy. Content is read once at startup.
func staticAsset(contentType, cacheControl string, body []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", cacheControl)
		c.Data(http.StatusOK, contentType, body)
	}
}

// securityHeaders applies a conservative set of security and caching-friendly
// response headers to every request.
func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		// The page is self-contained (inlineable styles + first-party CSS) so a
		// tight CSP is safe and boosts trust signals.
		h.Set("Content-Security-Policy",
			"default-src 'self'; "+
				"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; "+
				"font-src 'self' https://fonts.gstatic.com; "+
				"img-src 'self' data: https:; "+
				"script-src 'self'; "+
				"base-uri 'self'; "+
				"form-action 'self'; "+
				"frame-ancestors 'self'")
		c.Next()
	}
}

func main() {
	var (
		indexHTML = mustRead("web/index.html")
		notFound  = mustRead("web/404.html")
		stylesCSS = mustRead("web/styles.css")
		robots    = mustRead("web/robots.txt")
		sitemap   = mustRead("web/sitemap.xml")
		manifest  = mustRead("web/site.webmanifest")
		favicon   = mustRead("web/favicon.svg")
	)

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), securityHeaders(), gzip.Gzip(gzip.DefaultCompression))
	r.RedirectTrailingSlash = true

	// HTML: revalidate often so content edits go live quickly, but still allow
	// caching. Static, fingerprint-free assets get a long immutable cache below.
	const htmlCache = "public, max-age=0, must-revalidate"
	const assetCache = "public, max-age=86400"
	const immutable = "public, max-age=31536000, immutable"

	r.GET("/", staticAsset("text/html; charset=utf-8", htmlCache, indexHTML))
	r.GET("/index.html", func(c *gin.Context) { c.Redirect(http.StatusMovedPermanently, "/") })

	r.GET("/styles.css", staticAsset("text/css; charset=utf-8", immutable, stylesCSS))
	r.GET("/favicon.svg", staticAsset("image/svg+xml", immutable, favicon))
	r.GET("/site.webmanifest", staticAsset("application/manifest+json; charset=utf-8", assetCache, manifest))

	r.GET("/robots.txt", staticAsset("text/plain; charset=utf-8", assetCache, robots))
	r.GET("/sitemap.xml", staticAsset("application/xml; charset=utf-8", assetCache, sitemap))

	// Liveness/readiness probe for container orchestrators and uptime monitors.
	r.GET("/healthz", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	// Everything else: a styled 404 (still 200-fast, correct status code for SEO).
	r.NoRoute(func(c *gin.Context) {
		if strings.EqualFold(c.Request.Method, http.MethodGet) {
			c.Header("Cache-Control", "no-store")
			c.Data(http.StatusNotFound, "text/html; charset=utf-8", notFound)
			return
		}
		c.Status(http.StatusNotFound)
	})

	addr := ":" + port()
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Run the server and shut down gracefully on SIGINT/SIGTERM.
	go func() {
		log.Printf("tartan-truth listening on %s (canonical: %s)", addr, canonicalHost)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
	log.Println("server stopped")
}

// port returns the listen port from $PORT, defaulting to 8080.
func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}
