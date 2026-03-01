package main

import (
	"bytes"
	"net/url"

	"golang.org/x/net/html"
)

// ExtractURLs parses HTML content and extracts all URLs from <a> tags.
// It resolves relative URLs to absolute URLs using the provided baseURL.
// Only returns http and https URLs.
func ExtractURLs(baseURL string, content []byte) ([]string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	var urls []string
	tokenizer := html.NewTokenizer(bytes.NewReader(content))

	for {
		tokenType := tokenizer.Next()

		switch tokenType {
		case html.ErrorToken:
			return urls, nil
		case html.StartTagToken, html.SelfClosingTagToken:
			token := tokenizer.Token()
			if token.Data == "a" {
				for _, attr := range token.Attr {
					if attr.Key == "href" {
						href := attr.Val

						// Parse the href
						parsedURL, err := url.Parse(href)
						if err != nil {
							continue
						}

						// Resolve relative URLs to absolute
						absoluteURL := base.ResolveReference(parsedURL)

						// Only keep http/https URLs
						if absoluteURL.Scheme == "http" || absoluteURL.Scheme == "https" {
							urls = append(urls, absoluteURL.String())
						}
					}
				}
			}
		}
	}
}
