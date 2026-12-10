package reelshort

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
	hlsClient *hls.Client
}

func New(parsedURL *url.URL) *Client {
	return &Client{
		url: parsedURL,
	}
}

func (c *Client) Dial() error {
	client := (&secure.TLS{}).HTTPClient()
	log.Printf("[ReelShort] dial: %s", c.url.String())
	video, err := GetVideo(client, c.url)
	if err != nil {
		return err
	}
	log.Printf("[ReelShort] video title: %s", video.Name)
	c.info.Title = video.Name
	c.info.Icon = video.Icon

	if video.ContentURL == "" {
		return fmt.Errorf("not found content url: %#+v", video)
	}

	mediaURL, err := url.Parse(video.ContentURL)
	if err != nil {
		return err
	}

	c.hlsClient = hls.New(mediaURL)
	return c.hlsClient.Dial()
}

func (c *Client) Close() {
	log.Print("[ReelShort] close")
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
