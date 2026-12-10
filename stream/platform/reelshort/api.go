package reelshort

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
)

type Video struct {
	Icon       string `json:"-"`
	Name       string `json:"name"`
	ContentURL string `json:"contentUrl"`
}

func GetVideo(client *http.Client, htmlURL *url.URL) (*Video, error) {
	log.Printf("[ReelShort] request html: %s", htmlURL.String())
	resp, err := client.Get(htmlURL.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}

	m := regexp.MustCompile(`(?s)<script\s+type=["']application/ld\+json["']\s*>(.*?)</script>`).FindSubmatch(data)
	if len(m) < 2 {
		return nil, fmt.Errorf("not found video: %s", htmlURL.String())
	}

	result := struct {
		Graph []json.RawMessage `json:"@graph"`
	}{}
	if err = json.Unmarshal(m[1], &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	if len(result.Graph) < 1 {
		return nil, fmt.Errorf("not fount @graph: %s", htmlURL.String())
	}

	var video Video
	if err = json.Unmarshal(result.Graph[0], &video); err != nil {
		return nil, fmt.Errorf("failed to unmarshal @graph: %w", err)
	}

	m = regexp.MustCompile(`(?i)<link\b[^>]*\bhref\s*=\s*["']([^"']*)["'][^>]*>`).FindSubmatch(data)
	if len(m) > 0 {
		video.Icon = string(m[1])
	}

	return &video, nil
}
