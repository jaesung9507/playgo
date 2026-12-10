package cime

import (
	"errors"
	"fmt"
	"log"
	"net/http/cookiejar"
	"net/url"
	"path"
	"strings"

	"github.com/jaesung9507/playgo/secure"
	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/protocol/hls"
	"github.com/jaesung9507/playgo/stream/protocol/http"
)

type Client struct {
	info      stream.Info
	url       *url.URL
	hlsClient *hls.Client
	mp4Client *http.MP4Client
	tls       secure.TLS
}

func New(parsedURL *url.URL) *Client {
	parsedURL.Path = strings.TrimSuffix(parsedURL.Path, "/")
	return &Client{
		url: parsedURL,
	}
}

func (c *Client) Dial() (err error) {
	httpClient := c.tls.HTTPClient()
	httpClient.Jar, _ = cookiejar.New(nil)
	log.Printf("[CIME] dial: %s", c.url.String())
	var video *Video
	if channelPath, ok := strings.CutPrefix(c.url.Path, "/@"); ok {
		if channelSlug, tailPath, ok := strings.Cut(channelPath, "/"); ok {
			if tailPath == "live" {
				video, err = GetLiveVideo(httpClient, channelSlug)
			} else if vodID, ok := strings.CutPrefix(tailPath, "vods/"); ok {
				video, err = GetVODVideo(httpClient, channelSlug, vodID)
			}
		}
	} else if clipID, ok := strings.CutPrefix(c.url.Path, "/clips/"); ok {
		video, err = GetClipVideo(httpClient, clipID)
	}
	if err != nil {
		return err
	}

	var mediaURL *url.URL
	if video != nil {
		log.Printf("[CIME] video title: %s", video.Title)
		c.info.Title = video.Title
		c.info.Icon = video.Icon()

		if video.State != "ACTIVE" {
			return fmt.Errorf("state: %s", video.State)
		}

		if mediaURL, err = url.Parse(video.Playback.URL); err != nil {
			return err
		}

		if err = video.SignCookie(httpClient); err != nil {
			return fmt.Errorf("failed to sign cookie: %w", err)
		}
	}

	if mediaURL != nil {
		switch strings.ToLower(path.Ext(mediaURL.Path)) {
		case ".m3u8":
			c.hlsClient = hls.New(mediaURL)
			c.hlsClient.SetHTTPClient(httpClient)
			return c.hlsClient.Dial()
		case ".mp4":
			c.mp4Client = http.NewMP4Client(mediaURL)
			c.mp4Client.SetHTTPClient(httpClient)
			return c.mp4Client.Dial()
		}
	}

	return errors.New("not supported url")
}

func (c *Client) Close() {
	log.Print("[CIME] close")
	if c.hlsClient != nil {
		c.hlsClient.Close()
	}

	if c.mp4Client != nil {
		c.mp4Client.Close()
	}
}

func (c *Client) CodecData() ([]stream.Codec, error) {
	if c.hlsClient != nil {
		return c.hlsClient.CodecData()
	}

	if c.mp4Client != nil {
		return c.mp4Client.CodecData()
	}

	return nil, errors.New("not supported")
}

func (c *Client) PacketQueue() <-chan *stream.Packet {
	if c.hlsClient != nil {
		return c.hlsClient.PacketQueue()
	}

	if c.mp4Client != nil {
		return c.mp4Client.PacketQueue()
	}

	return nil
}

func (c *Client) CloseCh() <-chan any {
	if c.hlsClient != nil {
		return c.hlsClient.CloseCh()
	}

	if c.mp4Client != nil {
		return c.mp4Client.CloseCh()
	}

	return nil
}

func (c *Client) Info() stream.Info {
	return c.info
}

func (c *Client) Secure() (bool, bool, map[string]string) {
	return c.tls.Info()
}
