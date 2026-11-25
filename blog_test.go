package main

import (
	"strings"
	"testing"
	"time"

	"github.com/PedroBinotto/website/shared"
)

func TestParsePage(t *testing.T) {
	cases := map[string]int{"": 1, "abc": 1, "0": 1, "-3": 1, "1": 1, "7": 7}
	for in, want := range cases {
		if got := parsePage(in); got != want {
			t.Errorf("parsePage(%q) = %d, want %d", in, got, want)
		}
	}
	// huge values must not overflow the int32 offset
	if _, offset := pageBounds(parsePage("99999999999")); offset < 0 {
		t.Errorf("offset overflowed: %d", offset)
	}
}

func TestToBlogList(t *testing.T) {
	blogs := make([]shared.BlogPayload, blogPageSize+1)

	list := toBlogList(blogs, 2, "/blogs")
	if len(list.Blogs) != blogPageSize {
		t.Errorf("got %d blogs, want %d", len(list.Blogs), blogPageSize)
	}
	if list.NextURL != "/blogs?page=3" {
		t.Errorf("NextURL = %q", list.NextURL)
	}

	last := toBlogList(blogs[:3], 1, "/blogs")
	if len(last.Blogs) != 3 || last.NextURL != "" {
		t.Errorf("last page = %d blogs, NextURL %q", len(last.Blogs), last.NextURL)
	}
}

func TestRenderMarkdown(t *testing.T) {
	html, err := renderMarkdown("# Title\n\n![fig](/static/blog/x.png)\n\n<script>alert(1)</script>")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "<h1>Title</h1>") || !strings.Contains(html, `<img src="/static/blog/x.png" alt="fig"`) {
		t.Errorf("unexpected markdown output: %s", html)
	}
	if strings.Contains(html, "<script>") {
		t.Errorf("raw HTML was not stripped: %s", html)
	}
}

func TestBuildSitemap(t *testing.T) {
	out, err := buildSitemap("https://example.org/", []sitemapPost{
		{Slug: "hello-world", CreatedAt: time.Date(2025, 3, 4, 0, 0, 0, 0, time.UTC)},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`,
		"<loc>https://example.org/</loc>",
		"<loc>https://example.org/resume</loc>",
		"<loc>https://example.org/blog/hello-world</loc>",
		"<lastmod>2025-03-04</lastmod>",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("sitemap missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "playground") {
		t.Errorf("hidden playground page should not be in the sitemap")
	}
}
