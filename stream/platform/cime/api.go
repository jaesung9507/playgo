package cime

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
)

type Video struct {
	Type     string `json:"-"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	State    string `json:"state"`
	Playback struct {
		URL string `json:"url"`
	} `json:"playback"`
	rawHTML []byte `json:"-"`
}

type SignCookieReq struct {
	Type    string `json:"type"`
	ClipID  string `json:"clipId,omitempty"`
	VideoID string `json:"videoId,omitempty"`
}

func (v *Video) Icon() string {
	m := regexp.MustCompile(`(?is)<link\b[^>]*?\brel=["'][^"']*\bicon\b[^"']*["'][^>]*?\bhref=["']([^"']+)["'][^>]*?>`).FindSubmatch(v.rawHTML)
	if len(m) > 0 {
		return string(m[1])
	}

	return ""
}

func (v *Video) SignCookie(client *http.Client) error {
	switch v.Type {
	case "VIDEO":
		return SignCookie(client, SignCookieReq{
			Type:    v.Type,
			VideoID: v.ID,
		})
	case "CLIP":
		return SignCookie(client, SignCookieReq{
			Type:   v.Type,
			ClipID: v.ID,
		})
	}

	return nil
}

func GetLiveVideo(client *http.Client, channelSlug string) (*Video, error) {
	htmlURL := url.URL{
		Scheme: "https",
		Host:   "ci.me",
		Path:   fmt.Sprintf("@%s/live", channelSlug),
	}

	log.Printf("[CIME] request html: %s", htmlURL.String())
	resp, err := client.Get(htmlURL.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}

	m := regexp.MustCompile(`(?s)<script\s+type=["']application/json["']\s*>(.*?)</script>`).FindSubmatch(data)
	if len(m) < 2 {
		return nil, fmt.Errorf("not found video: channelSlug=%s", channelSlug)
	}

	result := &struct {
		Args []struct {
			BodyData struct {
				Live Video `json:"live"`
			} `json:"bodyData"`
		} `json:"args"`
	}{}
	if err = json.Unmarshal(m[1], result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	if len(result.Args) < 1 || len(result.Args[0].BodyData.Live.Playback.URL) <= 0 {
		return nil, fmt.Errorf("not found playback url: %+v", result)
	}

	video := &result.Args[0].BodyData.Live
	video.Type = "LIVE"
	video.rawHTML = data

	return video, nil
}

func GetVODVideo(client *http.Client, channelSlug, vodID string) (*Video, error) {
	htmlURL := url.URL{
		Scheme: "https",
		Host:   "ci.me",
		Path:   fmt.Sprintf("@%s/vods/%s", channelSlug, vodID),
	}

	log.Printf("[CIME] request html: %s", htmlURL.String())
	resp, err := client.Get(htmlURL.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}

	m := regexp.MustCompile(`(?s)<script\s+type=["']application/json["']\s*>(.*?)</script>`).FindSubmatch(data)
	if len(m) < 2 {
		return nil, fmt.Errorf("not found video: vod=%s", vodID)
	}

	result := &struct {
		Args []struct {
			BodyData struct {
				VOD Video `json:"vod"`
			} `json:"bodyData"`
		} `json:"args"`
	}{}
	if err = json.Unmarshal(m[1], result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	if len(result.Args) < 1 || len(result.Args[0].BodyData.VOD.Playback.URL) <= 0 {
		return nil, fmt.Errorf("not found playback url: %+v", result)
	}

	video := &result.Args[0].BodyData.VOD
	video.Type = "VIDEO"
	video.rawHTML = data

	return video, nil
}

func GetClipVideo(client *http.Client, clipID string) (*Video, error) {
	htmlURL := url.URL{
		Scheme: "https",
		Host:   "ci.me",
		Path:   fmt.Sprintf("clips/%s", clipID),
	}

	log.Printf("[CIME] request html: %s", htmlURL.String())
	resp, err := client.Get(htmlURL.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}

	m := regexp.MustCompile(`(?s)<script\s+type=["']application/json["']\s*>(.*?)</script>`).FindSubmatch(data)
	if len(m) < 2 {
		return nil, fmt.Errorf("not found video: clip=%s", clipID)
	}

	result := &struct {
		Args []struct {
			BodyData struct {
				Clips []Video `json:"clips"`
			} `json:"bodyData"`
		} `json:"args"`
	}{}
	if err = json.Unmarshal(m[1], result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	for _, args := range result.Args {
		for _, clip := range args.BodyData.Clips {
			if clip.ID == clipID {
				clip.Type = "CLIP"
				clip.rawHTML = data
				return &clip, nil
			}
		}
	}

	return nil, fmt.Errorf("not found playback url: %+v", result)
}

func SignCookie(client *http.Client, payload SignCookieReq) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal body: %w", err)
	}

	apiURL := url.URL{
		Scheme: "https",
		Host:   "ci.me",
		Path:   "/api/app/streams/sign-cookie",
	}

	log.Printf("[CIME] request api: %s", apiURL.String())
	req, err := http.NewRequest(http.MethodPost, apiURL.String(), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status code: %s", resp.Status)
	}

	return nil
}
