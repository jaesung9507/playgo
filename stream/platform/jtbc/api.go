package jtbc

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
	"regexp"
)

type Video struct {
	Title      string
	HLS        map[string]string
	DefaultHLS string
}

func GetAPIURL(client *http.Client, htmlURL *url.URL) (string, error) {
	log.Printf("[JTBC] request html: %s", htmlURL)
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

	m := regexp.MustCompile(`video\s*:\s*'([^']+)'`).FindSubmatch(data)
	if len(m) < 2 {
		return "", fmt.Errorf("not found video: %s", htmlURL.String())
	}

	return string(m[1]), nil
}

func GetNewsVideo(client *http.Client, htmlURL *url.URL) (*Video, error) {
	idx := path.Base(htmlURL.Path)
	return getVideo(client, fmt.Sprintf("https://api.jtbc.co.kr/v2/news/%s?articleIdx=%s", idx, idx))
}

func GetVideo(client *http.Client, htmlURL *url.URL) (*Video, error) {
	apiURL, err := GetAPIURL(client, htmlURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get api url: %w", err)
	}

	return getVideo(client, apiURL)
}

func getVideo(client *http.Client, apiURL string) (*Video, error) {
	log.Printf("[JTBC] request api: %s", apiURL)
	resp, err := client.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result := struct {
		Title   string `json:"title"`
		Sources struct {
			HLS map[string]struct {
				File          string `json:"file"`
				Default       bool   `json:"default"`
				StreamDefault bool   `json:"streamDefault"`
			} `json:"HLS"`
		} `json:"sources"`
	}{}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode json: %w", err)
	}

	video := &Video{
		Title: result.Title,
		HLS:   make(map[string]string),
	}
	for k, v := range result.Sources.HLS {
		video.HLS[k] = v.File
		if v.StreamDefault || (v.Default && video.DefaultHLS == "") {
			video.DefaultHLS = k
		}
	}

	return video, nil
}

func (v *Video) URL() string {
	if url, ok := v.HLS[v.DefaultHLS]; ok {
		return url
	}

	for _, hls := range v.HLS {
		return hls
	}

	return ""
}
