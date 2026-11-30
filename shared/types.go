package shared

import "time"

type Tag struct {
	// Url is the tag's slug; the tag page lives at /tags/{Url}
	Url         string `json:"url"`
	DisplayName string `json:"display_name"`
}

type BlogPayload struct {
	ID       int32
	Title    string
	Synopsis string
	// Url is the post's slug; the post lives at /blog/{Url}
	Url       string
	Body      string
	CreatedAt time.Time
	Tags      []Tag
}

// BlogList is one page of blog posts. NextURL is empty on the last page.
type BlogList struct {
	Blogs   []BlogPayload
	NextURL string
}

func BlogPath(slug string) string { return "/blog/" + slug }

func TagPath(slug string) string { return "/tags/" + slug }
