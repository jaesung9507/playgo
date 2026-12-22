package dailymotion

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
	Title string `json:"title"`
	XID   string `json:"xid"`
}

func GetVideo(client *http.Client, htmlURL *url.URL) (*Video, error) {
	log.Printf("[Dailymotion] request html: %s", htmlURL.String())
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

	m := regexp.MustCompile(`(?s)window\.videoInfo\s*=\s*(\{.*?\})\s*</script>`).FindSubmatch(data)
	if len(m) < 2 {
		return nil, fmt.Errorf("not found json data: %s", htmlURL.String())
	}

	result := struct {
		Video Video `json:"video"`
	}{}
	if err = json.Unmarshal(m[1], &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal json: %w", err)
	}

	return &result.Video, nil
}

func GetStreamURL(client *http.Client, videoID string) (string, error) {
	apiURL := url.URL{
		Scheme: "https",
		Host:   "geo.dailymotion.com",
		Path:   fmt.Sprintf("/videos/%s", videoID),
	}

	log.Printf("[Dailymotion] request api: %s", apiURL.String())
	resp, err := client.Get(apiURL.String())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status code: %d", resp.StatusCode)
	}

	result := struct {
		Stream struct {
			URL string `json:"url"`
		} `json:"stream"`
	}{}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode json: %w", err)
	}

	return result.Stream.URL, nil
}
