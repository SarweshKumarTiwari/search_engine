package crawler

import (
	"app/internal/repositories"
	"bytes"
	"strings"

	"golang.org/x/net/html"
)

var StopWords = map[string]struct{}{
	"a": {}, "able": {}, "about": {}, "above": {}, "across": {},
	"after": {}, "again": {}, "against": {}, "all": {}, "almost": {},
	"alone": {}, "along": {}, "already": {}, "also": {}, "although": {},
	"always": {}, "among": {}, "an": {}, "and": {}, "another": {},
	"any": {}, "anyone": {}, "anything": {}, "are": {}, "around": {},
	"as": {}, "at": {}, "away": {}, "be": {}, "been": {},
	"being": {}, "between": {}, "both": {}, "but": {}, "by": {},
	"can": {}, "cannot": {}, "could": {}, "dare": {}, "did": {},
	"do": {}, "does": {}, "doing": {}, "done": {}, "down": {},
	"during": {}, "each": {}, "either": {}, "else": {}, "ever": {},
	"every": {}, "everyone": {}, "everything": {}, "few": {}, "for": {},
	"from": {}, "further": {}, "get": {}, "got": {}, "had": {},
	"has": {}, "have": {}, "having": {}, "he": {}, "her": {},
	"here": {}, "him": {}, "his": {}, "how": {}, "however": {},
	"i": {}, "if": {}, "in": {}, "into": {}, "is": {},
	"it": {}, "its": {}, "itself": {}, "just": {}, "least": {},
	"let": {}, "like": {}, "likely": {}, "may": {}, "me": {},
	"might": {}, "more": {}, "most": {}, "much": {}, "must": {},
	"my": {}, "myself": {}, "need": {}, "neither": {}, "never": {},
	"no": {}, "nobody": {}, "none": {}, "nor": {}, "not": {},
	"nothing": {}, "now": {}, "of": {}, "off": {}, "often": {},
	"on": {}, "once": {}, "only": {}, "or": {}, "other": {},
	"our": {}, "out": {}, "over": {}, "own": {}, "per": {},
	"same": {}, "shall": {}, "she": {}, "should": {}, "since": {},
	"so": {}, "some": {}, "still": {}, "such": {}, "than": {},
	"that": {}, "the": {}, "their": {}, "them": {}, "then": {},
	"there": {}, "these": {}, "they": {}, "this": {}, "those": {},
	"though": {}, "through": {}, "to": {}, "too": {}, "under": {},
	"unless": {}, "until": {}, "up": {}, "us": {}, "very": {},
	"was": {}, "we": {}, "were": {}, "what": {}, "when": {},
	"where": {}, "whether": {}, "which": {}, "while": {}, "who": {},
	"whom": {}, "why": {}, "will": {}, "with": {}, "would": {},
	"yet": {}, "you": {}, "your": {}, "yours": {}, "yourself": {},
}

func IsStopWord(word string) bool {
	_, ok := StopWords[strings.ToLower(word)]
	return ok
}

type Metadata struct {
	Url         string
	Title       string
	Description string
	Keywords    []string
	Links       []string
}

func parser(page []byte, pagelinks []string, url string) {

	var metadata Metadata
	metadata.Title = ""
	metadata.Description = ""
	metadata.Links = pagelinks
	metadata.Url = url

	doc, err3 := html.Parse(bytes.NewReader(page))
	if err3 != nil {
		println("Error parsing HTML:", err3.Error())
		return
	}
	var getTitle func(*html.Node)
	getTitle = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "title" {
			if n.FirstChild != nil {
				metadata.Title = n.FirstChild.Data
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			getTitle(c)
		}
	}
	getTitle(doc)

	var getDescriptionFromHead func(*html.Node)
	getDescriptionFromHead = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "meta" {
			nameAttr, contentAttr := "", ""
			for _, attr := range n.Attr {
				switch strings.ToLower(attr.Key) {
				case "name":
					nameAttr = strings.ToLower(attr.Val)
				case "content":
					contentAttr = attr.Val
				}
			}
			if nameAttr == "description" && contentAttr != "" {
				metadata.Description = contentAttr
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			getDescriptionFromHead(c)
		}
	}
	getDescriptionFromHead(doc)

	var getAllHeadings func(*html.Node)
	getAllHeadings = func(n *html.Node) {
		if n.Type == html.ElementNode && (n.Data == "h1" || n.Data == "h2" || n.Data == "h3") {
			if n.FirstChild != nil {
				metadata.Keywords = append(metadata.Keywords, extractKeyWordsFromPage(n.FirstChild.Data)...)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			getAllHeadings(c)
		}
	}
	getAllHeadings(doc)
	err := repositories.InsertDocument("pages", metadata)
	if err != nil {
		println("Error inserting document:", err.Error())
		return
	}
}

func extractKeyWordsFromPage(pageContent string) []string {
	// Implementation for extracting keywords from page content
	splittedString := strings.Split(pageContent, " ")
	keywords := []string{}
	for _, word := range splittedString {
		if !IsStopWord(word) {
			if words := strings.TrimSpace(word); words != "" {
				word = words
				keywords = append(keywords, word)
			}
		}
	}
	return keywords
}
