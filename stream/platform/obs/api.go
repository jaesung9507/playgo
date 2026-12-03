package obs

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
)

func GetVideoURL(client *http.Client, htmlURL *url.URL) (string, error) {
	log.Printf("[OBS] request html: %s", htmlURL.String())
	resp, err := client.Get(htmlURL.String())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	m := regexp.MustCompile(`<source[^>]*\bsrc=["']([^"']+)["']`).FindSubmatch(data)
	if len(m) < 2 {
		return "", fmt.Errorf("not found video: %s", htmlURL.String())
	}

	return string(m[1]), nil
}
