package ebs

import (
	"errors"
	"log"
	"net/url"
	"path"
	"path/filepath"
	"strings"

	"github.com/jaesung9507/playgo/secure"
	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/protocol/hls"
	"github.com/jaesung9507/playgo/stream/protocol/http"
)

type Client struct {
	url       *url.URL
	hlsClient *hls.Client
	mp4Client *http.MP4Client
}

func New(parsedURL *url.URL) *Client {
	return &Client{
		url: parsedURL,
	}
}

func (c *Client) Dial() error {
	client := (&secure.TLS{}).HTTPClient()
	log.Printf("[EBS] dial: %s", c.url.String())
	var mediaURL *url.URL
	switch c.url.Hostname() {
	case "news.ebs.co.kr":
		rawURL, err := GetNewsVideoURL(client, c.url)
		if err != nil {
			return err
		}

		if mediaURL, err = url.Parse(rawURL); err != nil {
			return err
		}
	default:
		if strings.HasPrefix(c.url.Path, "/onair") {
			channelCode := c.url.Query().Get("channelCodeString")
			if channelCode == "" {
				channelCode = "tv"
			}

			rawURL, err := GetOnAirURL(client, channelCode)
			if err != nil {
				return err
			}

			if mediaURL, err = url.Parse(rawURL); err != nil {
				return err
			}
		} else {
			list, err := GetVideoURL(client, c.url)
			if err != nil {
				return err
			}

			for _, rawURL := range list {
				if mediaURL, err = url.Parse(rawURL); err != nil {
					return err
				}
				break
			}
		}
	}

	if mediaURL != nil {
		ext := filepath.Ext(path.Base(mediaURL.Path))
		switch ext {
		case ".m3u8":
			c.hlsClient = hls.New(mediaURL)
			return c.hlsClient.Dial()
		case ".mp4":
			c.mp4Client = http.NewMP4Client(mediaURL)
			return c.mp4Client.Dial()
		}
	}

	return errors.New("not supported url")
}

func (c *Client) Close() {
	log.Print("[EBS] close")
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
	return stream.Info{}
}

func (c *Client) Secure() (bool, bool, map[string]string) {
	if c.hlsClient != nil {
		return c.hlsClient.Secure()
	}

	if c.mp4Client != nil {
		return c.mp4Client.Secure()
	}

	return false, false, nil
}
