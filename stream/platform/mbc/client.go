package mbc

import (
	"errors"
	"fmt"
	"log"
	"net/url"
	"path"
	"path/filepath"
	"strconv"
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
}

func New(parsedURL *url.URL) *Client {
	return &Client{
		url: parsedURL,
	}
}

func (c *Client) Dial() error {
	client := (&secure.TLS{}).HTTPClient()
	log.Printf("[MBC] dial: %s", c.url.String())
	var mediaURL *url.URL
	switch c.url.Host {
	case "onair.imbc.com":
		if strings.HasPrefix(c.url.Path, "/MbicPlay") {
			var chid int
			if tmp := c.url.Query().Get("channelid"); tmp != "" {
				n, err := strconv.Atoi(tmp)
				if err != nil {
					return fmt.Errorf("invalid channelid: %w", err)
				}
				chid = n
			}

			rawURL, err := GetMbicPlayURL(client, chid)
			if err != nil {
				return err
			}

			if mediaURL, err = url.Parse(rawURL); err != nil {
				return err
			}
		} else {
			var chid int
			if tmp := c.url.Query().Get("chid"); tmp != "" {
				n, err := strconv.Atoi(tmp)
				if err != nil {
					return fmt.Errorf("invalid chid: %w", err)
				}
				chid = n
			}

			rawURL, err := GetOnAirURL(client, chid)
			if err != nil {
				return err
			}

			if mediaURL, err = url.Parse(rawURL); err != nil {
				return err
			}
		}
	case "playvod.imbc.com", "program.imbc.com":
		vod, err := GetVOD(client, c.url)
		if err != nil {
			return fmt.Errorf("failed to get vod info: %w", err)
		}
		log.Printf("[MBC] video title: %s", vod.ShareTxt)
		c.info.Title = vod.ShareTxt

		rawURL, err := vod.URL(client)
		if err != nil {
			return err
		}

		if mediaURL, err = url.Parse(rawURL); err != nil {
			return err
		}
	}

	if mediaURL != nil {
		ext := filepath.Ext(path.Base(mediaURL.Path))
		switch ext {
		case ".m3u8":
			c.hlsClient = hls.New(mediaURL)
			return c.hlsClient.DialWithHeader(map[string]string{
				"Referer": c.url.String(),
			})
		case ".mp4":
			c.mp4Client = http.NewMP4Client(mediaURL)
			return c.mp4Client.Dial()
		}
	}

	return errors.New("not supported url")
}

func (c *Client) Close() {
	log.Print("[MBC] close")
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
	if c.hlsClient != nil {
		return c.hlsClient.Secure()
	}

	if c.mp4Client != nil {
		return c.mp4Client.Secure()
	}

	return false, false, nil
}
