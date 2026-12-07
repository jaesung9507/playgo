package cime

import (
	"errors"
	"fmt"
	"log"
	"net/http/cookiejar"
	"net/url"
	"strings"

	"github.com/jaesung9507/playgo/secure"
	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/protocol/hls"
	"github.com/jaesung9507/playgo/stream/protocol/http"
)

type Client struct {
	url        *url.URL
	hlsClient  *hls.Client
	httpClient *http.MP4Client
	tls        secure.TLS
}

func New(parsedURL *url.URL) *Client {
	parsedURL.Path = strings.TrimSuffix(parsedURL.Path, "/")
	return &Client{
		url: parsedURL,
	}
}

func (c *Client) Dial() error {
	httpClient := c.tls.HTTPClient()
	httpClient.Jar, _ = cookiejar.New(nil)
	log.Printf("[CIME] dial: %s", c.url.String())
	var hlsURL, mp4URL *url.URL
	if channelPath, ok := strings.CutPrefix(c.url.Path, "/@"); ok {
		if channelSlug, tailPath, ok := strings.Cut(channelPath, "/"); ok {
			if tailPath == "live" {
				video, err := GetLiveVideo(httpClient, channelSlug)
				if err != nil {
					return err
				}
				log.Printf("[CIME] video title: %s", video.Title)

				hlsURL, err = url.Parse(video.URL)
				if err != nil {
					return err
				}
			} else if vodID, ok := strings.CutPrefix(tailPath, "vods/"); ok {
				video, err := GetVODVideo(httpClient, channelSlug, vodID)
				if err != nil {
					return err
				}
				log.Printf("[CIME] video title: %s", video.Title)

				hlsURL, err = url.Parse(video.URL)
				if err != nil {
					return err
				}

				if err = SignCookie(httpClient, SignCookieReq{
					Type:    "VIDEO",
					VideoID: vodID,
				}); err != nil {
					return fmt.Errorf("failed to sign cookie: %w", err)
				}
			}
		}
	} else if clipID, ok := strings.CutPrefix(c.url.Path, "/clips/"); ok {
		video, err := GetClipVideo(httpClient, clipID)
		if err != nil {
			return err
		}
		log.Printf("[CIME] video title: %s", video.Title)

		mp4URL, err = url.Parse(video.URL)
		if err != nil {
			return err
		}

		if err = SignCookie(httpClient, SignCookieReq{
			Type:   "CLIP",
			ClipID: clipID,
		}); err != nil {
			return fmt.Errorf("failed to sign cookie: %w", err)
		}
	}

	if hlsURL != nil {
		c.hlsClient = hls.New(hlsURL)
		c.hlsClient.SetHTTPClient(httpClient)
		return c.hlsClient.Dial()
	} else if mp4URL != nil {
		c.httpClient = http.NewMP4Client(mp4URL)
		c.httpClient.SetHTTPClient(httpClient)
		return c.httpClient.Dial()
	}

	return errors.New("not supported url")
}

func (c *Client) Close() {
	log.Print("[CIME] close")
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

func (c *Client) Secure() (bool, bool, map[string]string) {
	return c.tls.Info()
}
