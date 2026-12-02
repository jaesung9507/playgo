package ebs

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
)

func GetOnAirURL(client *http.Client, channelCode string) (string, error) {
	htmlURL := url.URL{
		Scheme:   "https",
		Host:     "www.ebs.co.kr",
		Path:     "/onair",
		RawQuery: url.Values{"channelCodeString": {channelCode}}.Encode(),
	}

	log.Printf("[EBS] request html: %s", htmlURL.String())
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

	m := regexp.MustCompile(`src\s*:\s*'([^']+)'`).FindSubmatch(data)
	if len(m) < 2 {
		return "", fmt.Errorf("not found src: %s", htmlURL.String())
	}

	return string(m[1]), nil
}

func GetVideoURL(client *http.Client, htmlURL *url.URL) (map[string]string, error) {
	log.Printf("[EBS] request html: %s", htmlURL.String())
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

	result := make(map[string]string)
	matches := regexp.MustCompile(`code:\s*'([^']+)'\s*,\s*label:\s*'([^']+)'\s*,\s*src:\s*'([^']+)'`).FindAllSubmatch(data, -1)
	for _, match := range matches {
		result[string(match[1])] = string(match[3])
	}

	return result, nil
}

func GetNewsVideoURL(client *http.Client, htmlURL *url.URL) (string, error) {
	log.Printf("[EBS] request html: %s", htmlURL.String())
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

	m := regexp.MustCompile(`ZoneCrypto\.ZoenAuthDecode\("(https?://[^"]+\.mp4[^"]*)"\)`).FindSubmatch(data)
	if len(m) < 2 {
		return "", fmt.Errorf("not found src: %s", htmlURL.String())
	}

	return string(m[1]), nil
}
