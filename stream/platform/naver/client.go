package naver

import (
	"errors"
	"fmt"
	"log"
	"net/http/cookiejar"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/jaesung9507/nvver"
	"github.com/jaesung9507/nvver/chzzk"
	"github.com/jaesung9507/nvver/clip"
	"github.com/jaesung9507/nvver/shoppinglive"
	"github.com/jaesung9507/nvver/webtoon"

	"github.com/jaesung9507/playgo/secure"
	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/protocol/hls"
	"github.com/jaesung9507/playgo/stream/protocol/http"
)

type Client struct {
	info       stream.Info
	url        *url.URL
	hlsClient  *hls.Client
	httpClient *http.MP4Client
}

func New(parsedURL *url.URL) *Client {
	return &Client{
		url: parsedURL,
	}
}

func (c *Client) Dial() error {
	httpClient := (&secure.TLS{}).HTTPClient()
	log.Printf("[NAVER] dial: %s", c.url.String())
	var hlsURL, mp4URL *url.URL
	switch c.url.Host {
	case "chzzk.naver.com":
		client := chzzk.NewClient(httpClient)
		if channelID, ok := strings.CutPrefix(c.url.Path, "/live/"); ok {
			liveDetail, err := client.GetLiveDetail(channelID)
			if err != nil {
				return err
			}
			c.info.Title = liveDetail.LiveTitle

			playback, err := liveDetail.GetLivePlayback()
			if err != nil {
				return err
			}

			rawURL := playback.HLSPath()
			if rawURL == "" {
				return fmt.Errorf("status: %s", liveDetail.Status)
			}

			hlsURL, err = url.Parse(rawURL)
			if err != nil {
				return err
			}
		} else if videoNo, ok := strings.CutPrefix(c.url.Path, "/video/"); ok {
			videoNo, err := strconv.ParseInt(videoNo, 10, 64)
			if err != nil {
				return err
			}

			video, err := client.GetVideoInfo(videoNo)
			if err != nil {
				return err
			}
			c.info.Title = video.VideoTitle

			if playback, err := video.GetLiveRewindPlayback(); err != nil {
				vods, err := client.GetVideoURL(video.VideoNo, video.VideoID, video.InKey)
				if err != nil {
					return err
				}

				resolution := 0
				for _, info := range vods {
					currentResolution := info.Width * info.Height
					if resolution < currentResolution {
						parsedURL, err := url.Parse(info.URL)
						if err != nil {
							continue
						}

						if ext := strings.ToLower(path.Ext(parsedURL.Path)); ext == ".m3u8" {
							hlsURL = parsedURL
							resolution = currentResolution
						}
					}
				}
			} else {
				if rawURL := playback.HLSPath(); rawURL != "" {
					hlsURL, err = url.Parse(rawURL)
					if err != nil {
						return err
					}
				}
			}
		} else if clipID, ok := strings.CutPrefix(c.url.Path, "/clips/"); ok {
			clipDetail, err := client.GetClipDetail(clipID)
			if err != nil {
				return err
			}
			log.Printf("[NAVER] clip title: %s", clipDetail.ClipTitle)
			c.info.Title = clipDetail.ClipTitle

			video, err := client.GetClip(clipDetail.ClipUID, clipDetail.VideoID)
			if err != nil {
				return err
			}
			c.info.Title = video.Name()

			for _, rawURL := range video.URL {
				parsedURL, err := url.Parse(rawURL)
				if err != nil {
					continue
				}

				if ext := strings.ToLower(path.Ext(parsedURL.Path)); ext == ".mp4" {
					mp4URL = parsedURL
					break
				}
			}
		}
	case "tv.naver.com":
		return nvver.ErrServiceDiscontinued
	case "view.shoppinglive.naver.com":
		client := shoppinglive.NewClient(httpClient)
		if broadcastID, ok := strings.CutPrefix(c.url.Path, "/lives/"); ok {
			broadcastID, err := strconv.ParseInt(broadcastID, 10, 64)
			if err != nil {
				return err
			}

			video, err := client.GetLiveInfo(broadcastID)
			if err != nil {
				return err
			}
			c.info.Title = video.Title

			rawURL := video.Playback.HLSPath()
			if rawURL == "" {
				return fmt.Errorf("not found hls path: %v", video.Playback)
			}

			hlsURL, err = url.Parse(rawURL)
			if err != nil {
				return err
			}
		} else if replayID, ok := strings.CutPrefix(c.url.Path, "/replays/"); ok {
			replayID, err := strconv.ParseInt(replayID, 10, 64)
			if err != nil {
				return err
			}

			video, err := client.GetReplayInfo(replayID)
			if err != nil {
				return err
			}
			c.info.Title = video.Title

			if rawURL := video.HLSPath(); rawURL != "" {
				hlsURL, err = url.Parse(rawURL)
				if err != nil {
					return err
				}
			} else {
				vods, err := client.GetReplayURL(video.ID, video.VODMediaURL)
				if err != nil {
					return err
				}

				resolution := 0
				for _, info := range vods {
					currentResolution := info.Width * info.Height
					if resolution < currentResolution {
						parsedURL, err := url.Parse(info.URL)
						if err != nil {
							continue
						}

						if ext := strings.ToLower(path.Ext(parsedURL.Path)); ext == ".m3u8" {
							if !strings.Contains(parsedURL.Path, "/cmaf/") {
								hlsURL = parsedURL
								resolution = currentResolution
							}
						}
					}
				}
			}
		} else if shortClipID, ok := strings.CutPrefix(c.url.Path, "/shortclips/"); ok {
			shortClipID, err := strconv.ParseInt(shortClipID, 10, 64)
			if err != nil {
				return err
			}

			video, err := client.GetShortClipInfo(shortClipID)
			if err != nil {
				return err
			}
			c.info.Title = video.Title

			vods, err := client.GetShortClipURL(video.ShortClipID, video.VODMediaURL)
			if err != nil {
				return err
			}

			resolution := 0
			for _, info := range vods {
				currentResolution := info.Width * info.Height
				if resolution < currentResolution {
					parsedURL, err := url.Parse(info.URL)
					if err != nil {
						continue
					}

					if ext := strings.ToLower(path.Ext(parsedURL.Path)); ext == ".m3u8" {
						if !strings.Contains(parsedURL.Path, "/cmaf/") {
							hlsURL = parsedURL
							resolution = currentResolution
						}
					}
				}
			}
		}
	case "comic.naver.com":
		httpClient.Jar, _ = cookiejar.New(nil)
		client := webtoon.NewClient(httpClient)
		if strings.HasPrefix(c.url.Path, "/cuts/") {
			cutsID := c.url.Query().Get("id")
			if cutsID == "" {
				return errors.New("not found cuts id")
			}

			token, err := client.GetCutsToken(cutsID)
			if err != nil {
				return err
			}

			cuts, err := client.GetCutsInfo(cutsID)
			if err != nil {
				return err
			}
			c.info.Title = cuts.Title

			vods, err := client.GetCutsURL(cutsID, cuts.AssetID(), token)
			if err != nil {
				return err
			}

			for _, info := range vods {
				parsedURL, err := url.Parse(info.URL)
				if err != nil {
					continue
				}

				if ext := strings.ToLower(path.Ext(parsedURL.Path)); ext == ".m3u8" {
					hlsURL = parsedURL
					break
				}
			}
		}
	case "m.naver.com":
		if c.url.Path == "/shorts" || c.url.Path == "/shorts/" {
			client := clip.NewClient(httpClient)
			id := c.url.Query().Get("seedMediaId")
			video, err := client.GetClip(id)
			if err != nil {
				return err
			}
			c.info.Title = video.Name()

			for _, rawURL := range video.URL {
				parsedURL, err := url.Parse(rawURL)
				if err != nil {
					continue
				}

				if ext := strings.ToLower(path.Ext(parsedURL.Path)); ext == ".mp4" {
					mp4URL = parsedURL
					break
				}
			}
		}
	}

	if hlsURL != nil {
		c.hlsClient = hls.New(hlsURL)
		return c.hlsClient.Dial()
	} else if mp4URL != nil {
		c.httpClient = http.NewMP4Client(mp4URL)
		return c.httpClient.Dial()
	}

	return errors.New("not supported url")
}

func (c *Client) Close() {
	log.Print("[NAVER] close")
	if c.hlsClient != nil {
		c.hlsClient.Close()
	}

	if c.httpClient != nil {
		c.httpClient.Close()
	}
}

func (c *Client) CodecData() ([]stream.Codec, error) {
	if c.hlsClient != nil {
		return c.hlsClient.CodecData()
	}

	if c.httpClient != nil {
		return c.httpClient.CodecData()
	}

	return nil, errors.New("not supported")
}

func (c *Client) PacketQueue() <-chan *stream.Packet {
	if c.hlsClient != nil {
		return c.hlsClient.PacketQueue()
	}

	if c.httpClient != nil {
		return c.httpClient.PacketQueue()
	}

	return nil
}

func (c *Client) CloseCh() <-chan any {
	if c.hlsClient != nil {
		return c.hlsClient.CloseCh()
	}

	if c.httpClient != nil {
		return c.httpClient.CloseCh()
	}

	return nil
}

func (c *Client) Info() stream.Info {
	return c.info
}

func (c *Client) Secure() (bool, bool, map[string]string) {
	if c.hlsClient != nil {
		return c.hlsClient.Secure()
	}

	if c.httpClient != nil {
		return c.httpClient.Secure()
	}

	return false, false, nil
}
