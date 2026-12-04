package tvchosun

import (
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

type Video struct {
	Title string
	URL   string
}

func GetOnAirURL(client *http.Client, htmlURL *url.URL) (*Video, error) {
	log.Printf("[TV CHOSUN] request html: %s", htmlURL.String())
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
		return nil, err
	}

	m := regexp.MustCompile(`var\s+channel\s*=\s*["'](CS\d+)["']`).FindSubmatch(data)
	if len(m) < 2 {
		return nil, fmt.Errorf("not found channel: %s", htmlURL.String())
	}

	m = regexp.MustCompile(`(?s)channel\s*===\s*["']` + string(m[1]) + `["'](.*?)obj\.videosrc`).FindSubmatch(data)
	if len(m) < 2 {
		return nil, fmt.Errorf("not found channel branch: %s", htmlURL.String())
	}

	urls := regexp.MustCompile(`url\s*=\s*["']([^"']+)["']`).FindAllSubmatch(m[1], -1)
	if len(urls) == 0 {
		return nil, fmt.Errorf("not found video: %s", htmlURL.String())
	}

	video := &Video{URL: string(urls[len(urls)-1][1])}
	m = regexp.MustCompile(`<p class="chennel">[^<]*</p>\s*<h3 class="title">([^<]+)</h3>`).FindSubmatch(data)
	if len(m) > 1 {
		video.Title = strings.Join(strings.Fields(html.UnescapeString(string(m[1]))), " ")
	}

	return video, nil
}

func GetVideoURL(client *http.Client, htmlURL *url.URL) (*Video, error) {
	log.Printf("[TV CHOSUN] request html: %s", htmlURL.String())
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
		return nil, err
	}

	m := regexp.MustCompile(`(?s)obj\.videosrc\s*=\s*["']([^"']+)["'].*?video_title\s*:\s*["']([^"']+)["']`).FindSubmatch(data)
	if len(m) < 3 {
		return nil, fmt.Errorf("not found video: %s", htmlURL.String())
	}

	return &Video{
		Title: string(m[2]),
		URL:   string(m[1]),
	}, nil
}
