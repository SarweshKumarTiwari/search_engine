package crawler

import (
	"io"
	"net/http"
	"net/url"
	"strings"
)

func convertUrlsInRegx(urlInStrings []string) []string {
	urls := []string{}
	for _, urlInString := range urlInStrings {
		firstPart := strings.ReplaceAll(urlInString, "*", ".*")
		finalConvertedUrl := strings.ReplaceAll(firstPart, "?", "\\?")
		urls = append(urls, finalConvertedUrl)
	}
	return urls
}

func getPemittedUrlsOfAWebsite(urlInString string) []string {
	url, err1 := url.Parse(urlInString)
	if err1 != nil {
		return []string{}
	}
	baseUrl := url.Scheme + "://" + url.Host
	robotsTxt, err2 := http.Get(baseUrl + "/robots.txt")
	if err2 != nil {
		return []string{}
	}
	readable, err := io.ReadAll(robotsTxt.Body)
	if err != nil {
		return []string{}
	}
	getLines := strings.Split(string(readable), "\n")
	dissallowedPaths := []string{}
	defer robotsTxt.Body.Close()

	agentType := ""
	for _, line := range getLines {
		agent := strings.Contains(line, "User-agent")
		disallow := strings.Contains(line, "Disallow")
		if agent {
			value := strings.Split(line, ":")
			if len(value) > 1 {
				trimedvalue := strings.TrimSpace(value[1])
				agentType = trimedvalue
			}
		}
		if disallow && agentType != "" && isAllowed(agentType) {
			value := strings.Split(line, ":")
			if len(value) > 1 {
				trimedvalue := strings.TrimSpace(value[1])
				dissallowedPaths = append(dissallowedPaths, trimedvalue)
			}
		}
	}
	return convertUrlsInRegx(dissallowedPaths)
}
