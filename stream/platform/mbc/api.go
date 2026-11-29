package mbc

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type VOD struct {
	ItemID      string
	BroadcastID string
	ShareTxt    string
	apiPath     string
	referer     string
}

type apiResp struct {
	Msg       string `json:"Msg"`
	MediaURL  string `json:"MediaURL"`
	MediaInfo struct {
		MediaURL string `json:"MediaURL"`
	} `json:"MediaInfo"`
}

func (r apiResp) URL() (string, error) {
	var mediaURL string
	if r.MediaInfo.MediaURL != "" {
		mediaURL = r.MediaInfo.MediaURL
	} else if r.MediaURL != "" {
		mediaURL = r.MediaURL
	} else {
		return "", fmt.Errorf("api msg: %s", r.Msg)
	}

	return mediaURL, nil
}

func GetOnAirURL(client *http.Client, chid int) (string, error) {
	apiURL := url.URL{
		Scheme: "https",
		Host:   "mediaapi.imbc.com",
		Path:   "/Player/OnAirURLUtil",
	}
	apiParams := url.Values{
		"type": {"PC"},
		"t":    {strconv.FormatInt(time.Now().UnixMilli(), 10)},
	}

	// chid 13-16 and 18 are the plus channels, addressed as ch=chid-12; 0 is On Air, the rest NVOD.
	if chid != 0 {
		if (chid > 12 && chid < 17) || chid == 18 { // PLUS
			apiParams.Set("ch", strconv.FormatInt(int64(chid)-12, 10))
			apiURL.Path = "/Player/OnAirPlusURLUtil"
		} else {
			apiParams.Set("chid", strconv.FormatInt(int64(chid), 10))
			apiURL.Path = "/Player/NVodURLUtil"
		}
	}
	apiURL.RawQuery = apiParams.Encode()

	log.Printf("[MBC] request api: %s", apiURL.String())
	req, err := http.NewRequest(http.MethodGet, apiURL.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Referer", fmt.Sprintf("https://onair.imbc.com/?chid=%d", chid))

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result apiResp
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode json: %w", err)
	}

	return result.URL()
}

func GetMbicPlayURL(client *http.Client, chid int) (string, error) {
	apiURL := url.URL{
		Scheme: "https",
		Host:   "mediaapi.imbc.com",
		Path:   "/Player/MbicPlayURLUtil",
		RawQuery: url.Values{
			"chid": {strconv.FormatInt(int64(chid), 10)},
			"type": {"PC"},
		}.Encode(),
	}

	log.Printf("[MBC] request api: %s", apiURL.String())
	req, err := http.NewRequest(http.MethodGet, apiURL.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Referer", fmt.Sprintf("https://onair.imbc.com/MbicPlay?channelid=%d", chid))

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result apiResp
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode json: %w", err)
	}

	return result.URL()
}

func GetVOD(client *http.Client, htmlURL *url.URL) (*VOD, error) {
	log.Printf("[MBC] request html: %s", htmlURL.String())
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

	m := regexp.MustCompile(`var\s+itemId\s*=\s*"?(-?\d+)"?`).FindSubmatch(data)
	if len(m) < 2 {
		return nil, fmt.Errorf("not found item id: %s", htmlURL.String())
	}

	result := &VOD{
		ItemID:      string(m[1]),
		BroadcastID: htmlURL.Query().Get("bid"),
		apiPath:     "/Player/PlayURLUtil",
		referer:     htmlURL.String(),
	}

	m = regexp.MustCompile(`var\s+broadcastId\s*=\s*"([^"]+)"`).FindSubmatch(data)
	if len(m) > 1 {
		result.BroadcastID = string(m[1])
	}

	m = regexp.MustCompile(`var\s+shareTxt\s*=\s*"([^"]+)"`).FindSubmatch(data)
	if len(m) > 1 {
		result.ShareTxt = html.UnescapeString(string(m[1]))
	}

	if strings.HasPrefix(htmlURL.Path, "/NowFree/FreePlay") {
		result.apiPath = "/Player/FreePlayURLUtil"
	}

	return result, nil
}

func (v *VOD) URL(client *http.Client) (string, error) {
	apiURL := url.URL{
		Scheme: "https",
		Host:   "mediaapi.imbc.com",
		Path:   v.apiPath,
		RawQuery: url.Values{
			"broadcastId": {v.BroadcastID},
			"itemid":      {v.ItemID},
			"t":           {strconv.FormatInt(time.Now().UnixMilli(), 10)},
		}.Encode(),
	}

	log.Printf("[MBC] request api: %s", apiURL.String())
	req, err := http.NewRequest(http.MethodGet, apiURL.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Referer", v.referer)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result apiResp
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode json: %w", err)
	}

	return result.URL()
}
