package vimeo

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"

	"github.com/jaesung9507/playgo/webstealth"
)

type Video struct {
	httpClient *http.Client
	ID         string
	Name       string
	Signature  string
	JWT        string
}

func (v *Video) getPlayerConfigURL() (string, error) {
	apiURL := url.URL{
		Scheme: "https",
		Host:   "vimeo.com",
		Path:   fmt.Sprintf("/api/v3/videos/%s", v.ID),
		RawQuery: url.Values{
			"anon_signature":       []string{v.Signature},
			"autoplay":             []string{"0"},
			"muted":                []string{"0"},
			"badge":                []string{"1"},
			"title":                []string{"0"},
			"portrait":             []string{"0"},
			"byline":               []string{"0"},
			"share":                []string{"1"},
			"like":                 []string{"1"},
			"watch_later":          []string{"1"},
			"transparent":          []string{"0"},
			"ask_ai":               []string{"0"},
			"transcript":           []string{"0"},
			"preload":              []string{"auto"},
			"chapters":             []string{"1"},
			"airplay":              []string{"1"},
			"audio_tracks":         []string{"1"},
			"chromecast":           []string{"1"},
			"cc":                   []string{"1"},
			"cc_track_menu":        []string{"1"},
			"disable_context_menu": []string{"0"},
			"colors":               []string{"000000,00adef,ffffff,000000"},
			"fullscreen":           []string{"1"},
			"vimeo_logo":           []string{"1"},
			"pip":                  []string{"1"},
			"playbar":              []string{"1"},
			"play_button_position": []string{"auto"},
			"quality_selector":     []string{"1"},
			"speed":                []string{"1"},
			"skipping_forward":     []string{"1"},
			"volume":               []string{"1"},
			"outro":                []string{"beginning"},
			"fields":               []string{"type,embed_player_config_url,width,height,live.recurring_event.link,live.recurring_event.stream_privacy.unlisted_hash,player_embed_url"},
		}.Encode(),
	}

	req, err := http.NewRequest(http.MethodGet, apiURL.String(), nil)
	if err != nil {
		return "", fmt.Errorf("failed to new request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("jwt %s", v.JWT))

	log.Printf("[Vimeo] request api: %s", apiURL.String())
	resp, err := v.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to request: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		URL string `json:"embed_player_config_url"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode json: %w", err)
	}

	if result.URL == "" {
		return "", fmt.Errorf("not found player config url: status code=%d", resp.StatusCode)
	}

	return result.URL, nil
}

func (v *Video) GetHLSURL() (string, error) {
	playerConfigURL, err := v.getPlayerConfigURL()
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(http.MethodGet, playerConfigURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to new request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("jwt %s", v.JWT))

	log.Printf("[Vimeo] request api: %s", playerConfigURL)
	resp, err := v.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to request: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Req struct {
			Files struct {
				HLS struct {
					Captions string `json:"captions"`
					CDNs     map[string]struct {
						AVCURL string `json:"avc_url"`
					} `json:"cdns"`
					DefaultCDN string `json:"default_cdn"`
				} `json:"hls"`
			} `json:"files"`
		} `json:"request"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode json: %w", err)
	}

	hlsURL := result.Req.Files.HLS.Captions
	if hlsURL == "" {
		if _, ok := result.Req.Files.HLS.CDNs[result.Req.Files.HLS.DefaultCDN]; ok {
			hlsURL = result.Req.Files.HLS.CDNs[result.Req.Files.HLS.DefaultCDN].AVCURL
		} else {
			if len(result.Req.Files.HLS.CDNs) == 0 {
				return "", fmt.Errorf("not found hls url: status code=%d", resp.StatusCode)
			}

			for _, cdn := range result.Req.Files.HLS.CDNs {
				hlsURL = cdn.AVCURL
				break
			}
		}
	}

	return hlsURL, nil
}

func GetVideo(client *http.Client, htmlURL *url.URL) (*Video, error) {
	req, err := http.NewRequest(http.MethodGet, htmlURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to new request: %w", err)
	}
	webstealth.SetUserAgent(req)

	log.Printf("[Vimeo] request html: %s", htmlURL.String())
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}

	if webstealth.IsChallenge(data) {
		log.Printf("[Vimeo] challenge: %s", htmlURL.String())
		data, err = webstealth.HandleChallenge(htmlURL.String())
		if err != nil {
			return nil, fmt.Errorf("failed to challenge: %w", err)
		}
	}

	m := regexp.MustCompile(`(?s)<script [^>]*id="__NEXT_DATA__"[^>]*>(.*?)</script>`).FindSubmatch(data)
	if len(m) < 2 {
		return nil, fmt.Errorf("not found data: %s", htmlURL.String())
	}

	result := struct {
		Props struct {
			PageProps struct {
				ClipID       string `json:"clipId"`
				PageMetadata struct {
					ClipSignature string `json:"clipSignature"`
				} `json:"pageMetadata"`
				Clip struct {
					Name string `json:"name"`
				} `json:"clip"`
				ViewerBootstrap struct {
					JWT string `json:"jwt"`
				} `json:"viewerBootstrap"`
			} `json:"pageProps"`
		} `json:"props"`
	}{}
	if err = json.Unmarshal(m[1], &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	return &Video{
		httpClient: client,
		ID:         result.Props.PageProps.ClipID,
		Name:       result.Props.PageProps.Clip.Name,
		Signature:  result.Props.PageProps.PageMetadata.ClipSignature,
		JWT:        result.Props.PageProps.ViewerBootstrap.JWT,
	}, nil
}
