package peertube

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
)

type VideoStreamingPlaylists struct {
	PlaylistURL string `json:"playlistUrl"`
}

type Video struct {
	Name               string                    `json:"name"`
	StreamingPlaylists []VideoStreamingPlaylists `json:"streamingPlaylists"`
}

func GetVideo(client *http.Client, host, videoID string) (*Video, error) {
	apiURL := url.URL{
		Scheme: "https",
		Host:   host,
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

func GetIcon(host string) string {
	icons := map[string]string{
		"peertube.org": "https://peertube-org.s3.de.io.cloud.ovh.net/uploads/878f9787-8d0f-4db1-b64b-1b75bec25310.png",
	}

	return icons[host]
}
