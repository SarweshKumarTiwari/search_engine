package crawler

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

func convertUrlsInRegex(urlInStrings []string) []string {
	urls := []string{}
	for _, u := range urlInStrings {
		escaped := regexp.QuoteMeta(u)
		escaped = strings.ReplaceAll(escaped, `\*`, `.*`)
		urls = append(urls, escaped)
	}
	return urls
}

func getDisallowedUrlsOfAWebsite(urlInString string) []string {
	parsedURL, err := url.Parse(urlInString)
	if err != nil {
		return []string{}
	}

	baseUrl := parsedURL.Scheme + "://" + parsedURL.Host
	robotsTxt, err := http.Get(baseUrl + "/robots.txt")
	if err != nil {
		return []string{}
	}
	defer robotsTxt.Body.Close()

	if robotsTxt.StatusCode != 200 {
		return []string{}
	}

	readable, err := io.ReadAll(robotsTxt.Body)
	if err != nil {
		return []string{}
	}

	lines := strings.Split(string(readable), "\n")
	disallowedPaths := []string{}
	agentType := ""

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// skip comments
		if strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "User-agent:") {
			value := strings.SplitN(line, ":", 2)
			if len(value) == 2 {
				agentType = strings.TrimSpace(value[1])
			}
		}

		if strings.HasPrefix(line, "Disallow:") && agentType != "" && isAllowed(agentType) {
			value := strings.SplitN(line, ":", 2)
			if len(value) == 2 {
				trimmed := strings.TrimSpace(value[1])
				if trimmed != "" {
					disallowedPaths = append(disallowedPaths, trimmed)
				}
			}
		}
	}

	return convertUrlsInRegex(disallowedPaths)
}
