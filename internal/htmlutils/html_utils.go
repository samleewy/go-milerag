package htmlutils

import (
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

func StripHTML(body string) (string, error) {
	tagsToRemove := []string{"head", "style", "script", "string", ".show_advertisement", ".comments", ".pre-footer-disclaimer", ".tdm-title", ".tdb-tags", ".tdb-author-info", ".tdb-next-post", ".tdb_module_related", ".td-social-but-text", ".tdb_single_author"}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		return "", err
	}
	doc.Find(strings.Join(tagsToRemove, ",")).Remove()
	doc.Find("img").Each(func(_ int, s *goquery.Selection) {
		alt, hasAlt := s.Attr("alt")
		if hasAlt && alt != "" {
			s.ReplaceWithHtml(fmt.Sprintf("[image with alt text: %s]", alt))
		} else if src, hasSrc := s.Attr("src"); hasSrc {
			s.ReplaceWithHtml(fmt.Sprintf("[image with url: %s]", src))
		} else {
			s.Remove()
		}
	})
	doc.Find("*").Each(func(_ int, s *goquery.Selection) {
		var attrs []string
		for _, attr := range s.Nodes[0].Attr {
			attrs = append(attrs, attr.Key)
		}
		for _, key := range attrs {
			s.RemoveAttr(key)
		}
	})
	removeComments(doc.Selection.Nodes[0])

	html, err := doc.Html()
	if err != nil {
		return "", fmt.Errorf("unable to convert goquery doc to string html: %w", err)
	}
	return html, nil
}

func removeComments(n *html.Node) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		if c.Type == html.CommentNode {
			n.RemoveChild(c)
		} else {
			removeComments(c)
		}
		c = next
	}
}
