package crawler

import "strings"

var permissionForUserAgents = []string{"*"}

func SetBotName(botName string) {
	if botName == "" {
		permissionForUserAgents = []string{"*"}
		return
	}
	permissionForUserAgents = []string{"*", botName}
}

func isAllowed(url string) bool {
	for _, path := range permissionForUserAgents {
		if strings.Contains(url, path) {
			return true
		}
	}
	return false
}
