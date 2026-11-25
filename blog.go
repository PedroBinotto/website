package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/PedroBinotto/website/shared"
	generated "github.com/PedroBinotto/website/sqlc-generated"
	"github.com/PedroBinotto/website/templates"
	"github.com/a-h/templ"
	"github.com/labstack/echo/v4"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

const blogPageSize = 10

type App struct {
	db      *sql.DB
	siteURL string
}

// markdown renders post bodies. Raw HTML in the source is NOT rendered (goldmark's
// default), so a post body can never inject markup. Images use plain Markdown,
// e.g. ![alt](/static/blog/my-post/figure.png).
var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

func renderMarkdown(src string) (string, error) {
	var buf bytes.Buffer
	if err := markdown.Convert([]byte(src), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// parsePage reads the 1-based ?page= value, falling back to 1 when it is missing or invalid.
func parsePage(raw string) int {
	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 {
		return 1
	}
	// keep the SQL offset within int32
	if maxPage := math.MaxInt32/blogPageSize - 1; page > maxPage {
		return maxPage
	}
	return page
}

// pageBounds returns the LIMIT/OFFSET for a page. It asks for one extra row so
// the caller can tell whether there is a next page.
func pageBounds(page int) (limit, offset int32) {
	return blogPageSize + 1, int32((page - 1) * blogPageSize)
}

// toBlogList trims the extra look-ahead row and builds the "next page" URL.
func toBlogList(blogs []shared.BlogPayload, page int, basePath string) shared.BlogList {
	list := shared.BlogList{Blogs: blogs}
	if len(blogs) > blogPageSize {
		list.Blogs = blogs[:blogPageSize]
		list.NextURL = fmt.Sprintf("%s?page=%d", basePath, page+1)
	}
	return list
}

func toPayload(c echo.Context, id int32, title, synopsis, slug, body string, createdAt time.Time, tags interface{}) shared.BlogPayload {
	p := shared.BlogPayload{
		ID:        id,
		Title:     title,
		Synopsis:  synopsis,
		Url:       slug,
		Body:      body,
		CreatedAt: createdAt,
		Tags:      []shared.Tag{},
	}
	if tagBytes, ok := tags.([]byte); ok && len(tagBytes) > 0 {
		if err := json.Unmarshal(tagBytes, &p.Tags); err != nil {
			c.Logger().Warnf("failed to unmarshal tags for blog %d: %v", id, err)
		}
	}
	return p
}

func isHTMX(c echo.Context) bool {
	return c.Request().Header.Get("HX-Request") == "true"
}

// renderList renders either the whole page, or just the next batch of cards when
// HTMX is asking for more (infinite scroll).
func renderList(c echo.Context, list shared.BlogList, page templ.Component) error {
	if isHTMX(c) {
		return render(c, templates.BlogList(list))
	}
	return render(c, templates.Layout(page))
}

func (a *App) handleBlogs(c echo.Context) error {
	page := parsePage(c.QueryParam("page"))
	limit, offset := pageBounds(page)

	rows, err := generated.New(a.db).GetBlogs(c.Request().Context(), generated.GetBlogsParams{
		PageLimit:  limit,
		PageOffset: offset,
	})
	if err != nil {
		return err
	}

	blogs := make([]shared.BlogPayload, 0, len(rows))
	for _, r := range rows {
		blogs = append(blogs, toPayload(c, r.ID, r.Title, r.Synopsis, r.Url, r.Body, r.CreatedAt, r.Tags))
	}

	list := toBlogList(blogs, page, "/blogs")
	return renderList(c, list, templates.Blogs(list))
}

func (a *App) handleTag(c echo.Context) error {
	ctx := c.Request().Context()
	q := generated.New(a.db)

	tag, err := q.GetTagBySlug(ctx, c.Param("slug"))
	if errors.Is(err, sql.ErrNoRows) {
		return echo.ErrNotFound
	}
	if err != nil {
		return err
	}

	page := parsePage(c.QueryParam("page"))
	limit, offset := pageBounds(page)
	rows, err := q.GetBlogsByTag(ctx, generated.GetBlogsByTagParams{
		TagSlug:    tag.Url,
		PageLimit:  limit,
		PageOffset: offset,
	})
	if err != nil {
		return err
	}

	blogs := make([]shared.BlogPayload, 0, len(rows))
	for _, r := range rows {
		blogs = append(blogs, toPayload(c, r.ID, r.Title, r.Synopsis, r.Url, r.Body, r.CreatedAt, r.Tags))
	}

	list := toBlogList(blogs, page, shared.TagPath(tag.Url))
	return renderList(c, list, templates.TagBlogs(shared.Tag{Url: tag.Url, DisplayName: tag.DisplayName}, list))
}

func (a *App) handleBlog(c echo.Context) error {
	r, err := generated.New(a.db).GetBlogBySlug(c.Request().Context(), c.Param("slug"))
	if errors.Is(err, sql.ErrNoRows) {
		return echo.ErrNotFound
	}
	if err != nil {
		return err
	}

	blog := toPayload(c, r.ID, r.Title, r.Synopsis, r.Url, r.Body, r.CreatedAt, r.Tags)
	html, err := renderMarkdown(blog.Body)
	if err != nil {
		return err
	}
	return render(c, templates.Layout(templates.BlogPost(blog, html)))
}
