package peertube

import (
	"errors"
	"fmt"
	"log"
	"net/url"

	"github.com/jaesung9507/playgo/secure"
	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/protocol/hls"
)

type Client struct {
	info      stream.Info
	url       *url.URL
	config    *Config
	hlsClient *hls.Client
}

func New(parsedURL *url.URL, config *Config) *Client {
	return &Client{
		url:    parsedURL,
		config: config,
	}
}

func (c *Client) Dial() error {
	client := (&secure.TLS{}).HTTPClient()
	log.Printf("[PeerTube] dial: %s", c.url.String())

	video, err := GetVideo(client, c.url)
	if err != nil {
		return err
	}
	log.Printf("[PeerTube] video title: %s", video.Name)
	c.info.Title = video.Name
	c.info.Icon = c.config.GetFavicon()

	if len(video.StreamingPlaylists) == 0 {
		return fmt.Errorf("not found playlists: %s", video.Name)
	}

	rawURL := video.StreamingPlaylists[0].PlaylistURL
	if rawURL == "" {
		return fmt.Errorf("not found playlist url: %s", video.Name)
	}

	mediaURL, err := url.Parse(rawURL)
	if err != nil {
		return err
	}

	c.hlsClient = hls.New(mediaURL)
	return c.hlsClient.Dial()
}

func (c *Client) Close() {
	log.Print("[PeerTube] close")
	if c.hlsClient != nil {
		c.hlsClient.Close()
	}
}

func (c *Client) CodecData() ([]stream.Codec, error) {
	if c.hlsClient != nil {
		return c.hlsClient.CodecData()
	}

	return nil, errors.New("not supported")
}

func (c *Client) PacketQueue() <-chan *stream.Packet {
	if c.hlsClient != nil {
		return c.hlsClient.PacketQueue()
	}

	return nil
}

func (c *Client) CloseCh() <-chan any {
	if c.hlsClient != nil {
		return c.hlsClient.CloseCh()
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

	return false, false, nil
}
