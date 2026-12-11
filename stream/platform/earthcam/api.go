package earthcam

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
)

type Video struct {
	Title  string `json:"title"`
	Stream string `json:"stream"`
}

func GetVideo(client *http.Client, htmlURL *url.URL) (*Video, error) {
	log.Printf("[EarthCam] request html: %s", htmlURL.String())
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

	m := regexp.MustCompile(`(?s)\bvar\s+json_base\s*=\s*(\{.*?\});`).FindSubmatch(data)
	if len(m) < 2 {
		return nil, fmt.Errorf("not found json base: %s", htmlURL.String())
	}

	result := struct {
		Cam map[string]Video `json:"cam"`
	}{}
	if err = json.Unmarshal(m[1], &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal json: %w", err)
	}

	if video, ok := result.Cam[resp.Request.URL.Query().Get("cam")]; ok {
		return &video, nil
	}

	for _, video := range result.Cam {
		return &video, nil
	}

	return nil, errors.New("not found cam")
}
