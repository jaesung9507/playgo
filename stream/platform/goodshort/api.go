package goodshort

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
)

type Book struct {
	BookName string `json:"bookName"`
}

type Chapter struct {
	ChapterName string `json:"chapterName"`
	Price       int    `json:"price"`
	M3U8Path    string `json:"m3u8Path"`
}

type Video struct {
	BookInfo    Book    `json:"bookInfo"`
	ChapterInfo Chapter `json:"chapterInfo"`
}

func (v *Video) Title() string {
	if v.ChapterInfo.ChapterName != "" {
		return fmt.Sprintf("%s (%s)", v.BookInfo.BookName, v.ChapterInfo.ChapterName)
	}

	return v.BookInfo.BookName
}

func GetVideo(client *http.Client, htmlURL *url.URL) (*Video, error) {
	log.Printf("[GoodShort] request html: %s", htmlURL.String())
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

	m := regexp.MustCompile(`(?s)window\.__INITIAL_STATE__\s*=\s*(\{.*?\})\s*;`).FindSubmatch(data)
	if len(m) < 2 {
		return nil, fmt.Errorf("not found video: %s", htmlURL.String())
	}

	result := struct {
		Video Video `json:"BookRead"`
	}{}
	if err = json.Unmarshal(m[1], &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	return &result.Video, nil
}
