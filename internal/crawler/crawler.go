package crawler

import (
	"bytes"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

func isLinkAllowed(link string, disallowedPaths []string, baseUrl string) bool {
	route := strings.TrimPrefix(link, baseUrl)
	for _, path := range disallowedPaths {
		reg, err := regexp.Compile("^" + path)
		if err != nil {
			continue
		}
		if reg.MatchString(route) {
			return false
		}
	}
	return true
}

func HasNoIndex(resp []byte) (bool, error) {
	doc, err := html.Parse(bytes.NewReader(resp))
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

func getAllLinksFromPage(page []byte, baseUrl string) []string {
	var links []string
	var traverse func(*html.Node)

	doc, err := html.Parse(bytes.NewReader(page))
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

func IsZipFile(urlInString string) bool {
	var files = []string{".zip", ".rar", ".7z", ".tar", ".gz", ".zip", ".pkg", ".iso", ".dmg", ".exe", ".msi", ".apk"}
	for _, file := range files {
		if strings.HasSuffix(urlInString, file) {
			return true
		}
	}
	return false
}

func crawlerBot(urlInString string) []string {
	result, err := getPage(urlInString)
	if err != nil {
		println("Error fetching page:", err.Error())
		return []string{}
	}
	if IsZipFile(urlInString) {
		println("Skipping zip file:", urlInString)
		return []string{}
	}
	noIndex, err := HasNoIndex(result)
	if err != nil {
		println("Error checking for noindex:", err.Error())
		return []string{}
	}
	if noIndex {
		return []string{}
	}
	links := getAllLinksFromPage(result, urlInString)
	disallowedPaths := getDisallowedUrlsOfAWebsite(urlInString)
	updatedLinks := []string{}
	uniqueLinks := make(map[string]bool)
	for _, link := range links {
		if isLinkAllowed(link, disallowedPaths, urlInString) {
			if uniqueLinks[link] || IsZipFile(link) {
				continue
			}
			uniqueLinks[link] = true
			if link != "" && link[0] == '/' {
				updatedLinks = append(updatedLinks, urlInString+link)
			} else {
				updatedLinks = append(updatedLinks, link)
			}
		} else {
			println("Disallowed Link:", link)
		}
	}
	parser(result, updatedLinks, urlInString)
	return updatedLinks
}
