package dailymotion

import (
	"errors"
	"log"
	"net/url"

	"github.com/jaesung9507/playgo/secure"
	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/protocol/hls"
	"github.com/jaesung9507/playgo/webstealth"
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
	log.Printf("[Dailymotion] dial: %s", c.url.String())
	video, err := GetVideo(client, c.url)
	if err != nil {
		return err
	}
	log.Printf("[Dailymotion] video title: %s", video.Title)
	c.info.Title = video.Title

	rawURL, err := GetStreamURL(client, video.XID)
	if err != nil {
		return err
	}

	mediaURL, err := url.Parse(rawURL)
	if err != nil {
		return err
	}

	c.hlsClient = hls.New(mediaURL)
	return c.hlsClient.DialWithHeader(map[string]string{
		"User-Agent": webstealth.UserAgent,
		"Priority":   "u=1, i",
		"Referer":    "https://geo.dailymotion.com/",
	})
}

func (c *Client) Close() {
	log.Print("[Dailymotion] close")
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
