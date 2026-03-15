package crawler

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

func isLinkAllowed(link string, disallowedPaths []string, baseUrl string) bool {
	route := strings.TrimPrefix(link, baseUrl)
	for _, path := range disallowedPaths {
		reg := regexp.MustCompile(path)
		if reg.MatchString(route) {
			return false
		}
	}
	return true
}

func HasNoIndex(resp *http.Response) (bool, error) {
	doc, err := html.Parse(resp.Body)
	if err != nil {
		return false, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var checkNode func(*html.Node) bool
	checkNode = func(n *html.Node) bool {
		if n.Type == html.ElementNode && n.Data == "meta" {
			nameVal, contentVal := "", ""
			for _, attr := range n.Attr {
				switch strings.ToLower(attr.Key) {
				case "name":
					nameVal = strings.ToLower(attr.Val)
				case "content":
					contentVal = strings.ToLower(attr.Val)
				}
			}
			if nameVal == "robots" && strings.Contains(contentVal, "noindex") {
				return true
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if checkNode(c) {
				return true
			}
		}
		return false
	}

	return checkNode(doc), nil
}

func resolveURL(href string, baseUrl string) string {
	href = strings.TrimSpace(href)

	// skip empty, anchors, javascript, mailto
	if href == "" || strings.HasPrefix(href, "#") ||
		strings.HasPrefix(href, "javascript:") ||
		strings.HasPrefix(href, "mailto:") ||
		strings.HasPrefix(href, "tel:") {
		return ""
	}

	parsed, err := url.Parse(href)
	if err != nil {
		return ""
	}
	current, err2 := url.Parse(baseUrl)
	if err2 != nil {
		return ""
	}

	// resolve relative URLs against base
	resolved := current.ResolveReference(parsed)

	// only crawl same domain
	if resolved.Host != current.Host {
		return ""
	}

	// normalize: remove fragments
	resolved.Fragment = ""

	return resolved.String()
}

func getAllLinksFromPage(page *http.Response, baseUrl string) []string {
	var links []string
	var traverse func(*html.Node)

	doc, err := html.Parse(page.Body)
	if err != nil {
		println("error in parsing :", err.Error())
		return nil
	}

	traverse = func(n *html.Node) {
		// println(n.Data, "this is node data")
		// println(n.Type, "this is node type")
		// println(html.ElementNode, "this is node Node type")
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					link := resolveURL(attr.Val, baseUrl)
					if link != "" {
						links = append(links, link)
					}
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {

			traverse(child)
		}
	}

	traverse(doc)
	return links
}

func crawlerBot(urlInString string) []string {
	result := getPage(urlInString)
	noIndex, err := HasNoIndex(result)
	if err != nil {
		println("Error checking for noindex:", err.Error())
		return []string{}
	}
	if noIndex {
		return []string{}
	}
	result2 := getPage(urlInString)
	links := getAllLinksFromPage(result2, urlInString)
	disallowedPaths := getPemittedUrlsOfAWebsite(urlInString)
	updatedLinks := []string{}
	for _, link := range links {
		if isLinkAllowed(link, disallowedPaths, urlInString) {
			if link != "" && link[0] == '/' {
				updatedLinks = append(updatedLinks, urlInString+link)
			} else {
				updatedLinks = append(updatedLinks, link)
			}
		} else {
			println("Disallowed Link:", link)
		}
	}
	result3 := getPage(urlInString)
	parser(result3, updatedLinks, urlInString)
	return updatedLinks
}
