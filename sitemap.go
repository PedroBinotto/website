package main

import (
	"encoding/xml"
	"net/http"
	"strings"
	"time"

	"github.com/PedroBinotto/website/shared"
	generated "github.com/PedroBinotto/website/sqlc-generated"
	"github.com/labstack/echo/v4"
)

// staticSitemapPages are the public, non-database pages listed in the sitemap.
var staticSitemapPages = []sitemapURL{
	{Loc: "/", Priority: "1.00"},
	{Loc: "/resume", Priority: "0.80"},
	{Loc: "/blogs", Priority: "0.80"},
	{Loc: "/hello", Priority: "0.80"},
}

type sitemapURL struct {
	Loc      string `xml:"loc"`
	LastMod  string `xml:"lastmod,omitempty"`
	Priority string `xml:"priority,omitempty"`
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapPost struct {
	Slug      string
	CreatedAt time.Time
}

// buildSitemap returns the sitemap XML for the static pages plus every blog post.
func buildSitemap(siteURL string, posts []sitemapPost) ([]byte, error) {
	base := strings.TrimRight(siteURL, "/")
	set := sitemapURLSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}

	for _, p := range staticSitemapPages {
		p.Loc = base + p.Loc
		set.URLs = append(set.URLs, p)
	}
	for _, p := range posts {
		set.URLs = append(set.URLs, sitemapURL{
			Loc:      base + shared.BlogPath(p.Slug),
			LastMod:  p.CreatedAt.Format("2006-01-02"),
			Priority: "0.60",
		})
	}

	out, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), out...), nil
}

func (a *App) handleSitemap(c echo.Context) error {
	rows, err := generated.New(a.db).GetSitemapBlogs(c.Request().Context())
	if err != nil {
		return err
	}
	posts := make([]sitemapPost, 0, len(rows))
	for _, r := range rows {
		posts = append(posts, sitemapPost{Slug: r.Url, CreatedAt: r.CreatedAt})
	}

	body, err := buildSitemap(a.siteURL, posts)
	if err != nil {
		return err
	}
	return c.Blob(http.StatusOK, echo.MIMEApplicationXMLCharsetUTF8, body)
}
