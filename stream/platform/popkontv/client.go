package popkontv

import (
	"errors"
	"io"
	"log"
	"net/url"
	"strings"

	"github.com/jaesung9507/playgo/secure"
	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/format/mp4"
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
	var tls secure.TLS
	client := tls.HTTPClient()
	log.Printf("[PopkonTV] dial: %s", c.url.String())
	var hlsURL, mp4URL *url.URL
	if strings.HasPrefix(c.url.Path, "/live/view") {
		live, err := GetLiveInfo(client, c.url.String())
		if err != nil {
			return err
		}
		log.Printf("[PopkonTV] video title: %s", live.Title)
		c.info.Title = live.Title

		rawURL, err := live.GetHLSURL(client)
		if err != nil {
			return err
		}

		hlsURL, err = url.Parse(rawURL)
		if err != nil {
			return err
		}
	} else if strings.HasPrefix(c.url.Path, "/vod/") {
		vod, err := GetVODInfo(client, c.url.String())
		if err != nil {
			return err
		}
		log.Printf("[PopkonTV] video title: %s", vod.Title)
		c.info.Title = vod.Title

		mp4URL, err = url.Parse(vod.Address)
		if err != nil {
			return err
		}
	} else if strings.HasPrefix(c.url.Path, "/clip/") {
		clip, err := GetClipInfo(client, c.url.String())
		if err != nil {
			return err
		}
		log.Printf("[PopkonTV] video title: %s", clip.Title)
		c.info.Title = clip.Title

		mp4URL, err = url.Parse(clip.Address)
		if err != nil {
			return err
		}
	}

	if hlsURL != nil {
		c.hlsClient = hls.New(hlsURL)
		return c.hlsClient.Dial()
	} else if mp4URL != nil {
		c.mp4Client = http.NewMP4Client(mp4URL)
		c.mp4Client.SetNewDemuxer(func(r io.ReadSeeker) stream.Demuxer {
			return mp4.NewDemuxer(r)
		})
		return c.mp4Client.Dial()
	}

	return errors.New("not supported url")
}

func (c *Client) Close() {
	log.Print("[PopkonTV] close")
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
