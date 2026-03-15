package crawler

import (
	"net/http"
)

func getPage(urlInString string) *http.Response {
	resp, err := http.Get(urlInString)
	if err != nil {
		println("Error fetching URL:", err.Error())
		return nil
	}
	return resp
}
