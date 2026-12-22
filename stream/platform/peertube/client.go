package peertube

import (
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"

	"github.com/jaesung9507/playgo/secure"
	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/protocol/hls"
)

type Client struct {
	info      stream.Info
	url       *url.URL
	hlsClient *hls.Client
}

func New(parsedURL *url.URL) *Client {
	return &Client{
		url: parsedURL,
	}
}

func (c *Client) Dial() error {
	client := (&secure.TLS{}).HTTPClient()
	log.Printf("[PeerTube] dial: %s", c.url.String())
	videoID, ok := strings.CutPrefix(c.url.Path, "/w/")
	if !ok {
		return fmt.Errorf("not supported url: %s", c.url.String())
	}

	video, err := GetVideo(client, c.url.Host, videoID)
	if err != nil {
		return err
	}
	log.Printf("[PeerTube] video title: %s", video.Name)
	c.info.Title = video.Name
	c.info.Icon = GetIcon(c.url.Host)

	if len(video.StreamingPlaylists) == 0 {
		return fmt.Errorf("not found playlists: %s", video.Name)
	}

	mediaURL, err := url.Parse(video.StreamingPlaylists[0].PlaylistURL)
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
