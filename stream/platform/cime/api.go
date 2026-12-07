package cime

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
)

type Video struct {
	Title string
	URL   string
}

type SignCookieReq struct {
	Type    string `json:"type"`
	ClipID  string `json:"clipId,omitempty"`
	VideoID string `json:"videoId,omitempty"`
}

func GetLiveVideo(client *http.Client, channelSlug string) (*Video, error) {
	resp, err := client.Get(fmt.Sprintf("https://ci.me/@%s/live", channelSlug))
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
				Live struct {
					Title    string `json:"title"`
					Playback struct {
						URL string `json:"url"`
					} `json:"playback"`
				} `json:"live"`
			} `json:"bodyData"`
		} `json:"args"`
	}{}
	if err = json.Unmarshal(m[1], result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	if len(result.Args) < 1 || len(result.Args[0].BodyData.Live.Playback.URL) <= 0 {
		return nil, fmt.Errorf("not found playback url: %+v", result)
	}

	return &Video{
		Title: result.Args[0].BodyData.Live.Title,
		URL:   result.Args[0].BodyData.Live.Playback.URL,
	}, nil
}

func GetVODVideo(client *http.Client, channelSlug, vodID string) (*Video, error) {
	resp, err := client.Get(fmt.Sprintf("https://ci.me/@%s/vods/%s", channelSlug, vodID))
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
				VOD struct {
					Title    string `json:"title"`
					Playback struct {
						URL string `json:"url"`
					} `json:"playback"`
				} `json:"vod"`
			} `json:"bodyData"`
		} `json:"args"`
	}{}
	if err = json.Unmarshal(m[1], result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	if len(result.Args) < 1 || len(result.Args[0].BodyData.VOD.Playback.URL) <= 0 {
		return nil, fmt.Errorf("not found playback url: %+v", result)
	}

	return &Video{
		Title: result.Args[0].BodyData.VOD.Title,
		URL:   result.Args[0].BodyData.VOD.Playback.URL,
	}, nil
}

func GetClipVideo(client *http.Client, clipID string) (*Video, error) {
	resp, err := client.Get(fmt.Sprintf("https://ci.me/clips/%s", clipID))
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
				Clips []struct {
					ID       string `json:"id"`
					Title    string `json:"title"`
					Playback struct {
						URL string `json:"url"`
					} `json:"playback"`
				} `json:"clips"`
			} `json:"bodyData"`
		} `json:"args"`
	}{}
	if err = json.Unmarshal(m[1], result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	for _, args := range result.Args {
		for _, clip := range args.BodyData.Clips {
			if clip.ID == clipID {
				return &Video{
					Title: clip.Title,
					URL:   clip.Playback.URL,
				}, nil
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

	req, err := http.NewRequest(http.MethodPost, "https://ci.me/api/app/streams/sign-cookie", bytes.NewReader(body))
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
