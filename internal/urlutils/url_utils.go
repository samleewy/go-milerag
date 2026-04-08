package urlutils

import (
	"net/url"
	"strings"
)

func UrlToSlug(rawURL string) string {
	u, _ := url.Parse(rawURL)
	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	slug := segments[len(segments)-1] // "review-uob-ppv"
	return slug
}
