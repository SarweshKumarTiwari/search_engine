package crawler

import (
	"io"
	"net/http"
)

func getPage(urlInString string) ([]byte, error) {
	resp, err := http.Get(urlInString)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
