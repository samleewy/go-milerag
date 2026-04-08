package main

import (
	"fmt"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
)

func convertHtmlToMarkdown(html string) (string, error) {
	markdownConverter := converter.NewConverter(converter.WithPlugins(base.NewBasePlugin(), table.NewTablePlugin(), commonmark.NewCommonmarkPlugin(commonmark.WithBulletListMarker("-"))))
	markdownConverter.Register.RendererFor("table", converter.TagTypeBlock, base.RenderAsHTML, converter.PriorityEarly)
	markdown, err := markdownConverter.ConvertString(html)
	if err != nil {
		return "", fmt.Errorf("convertHtmlToMarkdown: %w", err)
	}
	return markdown, nil
}
