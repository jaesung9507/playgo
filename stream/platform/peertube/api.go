package peertube

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
)

type VideoStreamingPlaylists struct {
	PlaylistURL string `json:"playlistUrl"`
}

type Video struct {
	Name               string                    `json:"name"`
	StreamingPlaylists []VideoStreamingPlaylists `json:"streamingPlaylists"`
}

func ParseVideoPath(path string) (videoID string, ok bool) {
	for _, prefix := range []string{"/w/", "/videos/watch/"} {
		videoID, ok = strings.CutPrefix(path, prefix)
		if !ok {
			continue
		}
		if videoID == "" || strings.Contains(videoID, "/") {
			return "", false
		}

		return videoID, true
	}

	return "", false
}

func GetVideo(client *http.Client, videoURL *url.URL) (*Video, error) {
	videoID, ok := ParseVideoPath(videoURL.Path)
	if !ok {
		return nil, fmt.Errorf("not supported url: %s", videoURL.String())
	}

	apiURL := url.URL{
		Scheme: videoURL.Scheme,
		Host:   videoURL.Host,
		Path:   fmt.Sprintf("/api/v1/videos/%s", videoID),
	}

	log.Printf("[PeerTube] request api: %s", apiURL.String())
	resp, err := client.Get(apiURL.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	var video Video
	if err = json.NewDecoder(resp.Body).Decode(&video); err != nil {
		return nil, fmt.Errorf("failed to decode json: %w", err)
	}

	return &video, nil
}

type Logo struct {
	Type    string `json:"type"`
	FileURL string `json:"fileUrl"`
}

type Config struct {
	ServerVersion string `json:"serverVersion"`
	Instance      struct {
		Name string `json:"name"`
		Logo []Logo `json:"logo"`
	} `json:"instance"`
}

func (c *Config) GetFavicon() (faviconURL string) {
	for _, logo := range c.Instance.Logo {
		if logo.Type == "favicon" && logo.FileURL != "" {
			return logo.FileURL
		}
	}

	return
}

func GetConfig(ctx context.Context, client *http.Client, scheme, host string) (*Config, error) {
	apiURL := url.URL{
		Scheme: scheme,
		Host:   host,
		Path:   "/api/v1/config",
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to new request: %w", err)
	}

	log.Printf("[PeerTube] request api: %s", apiURL.String())
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	var config Config
	if err = json.NewDecoder(resp.Body).Decode(&config); err != nil {
		return nil, fmt.Errorf("failed to decode json: %w", err)
	}

	return &config, nil
}
