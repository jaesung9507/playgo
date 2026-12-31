package youtube

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"reflect"
	"strings"
	"unsafe"

	"github.com/kkdai/youtube/v2"

	"github.com/jaesung9507/playgo/secure"
	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/format/fmp4"
	"github.com/jaesung9507/playgo/stream/protocol/hls"
	"github.com/jaesung9507/playgo/stream/protocol/http"
)

type Client struct {
	info      stream.Info
	url       *url.URL
	hlsClient *hls.Client
	mp4Client stream.Client
}

func New(parsedURL *url.URL) *Client {
	return &Client{url: parsedURL}
}

func setClientInfo(c *youtube.Client, info *youtube.ClientInfo) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()

	clientInfo := reflect.ValueOf(c).Elem().FieldByName("client")
	reflect.NewAt(
		clientInfo.Type(),
		unsafe.Pointer(clientInfo.UnsafeAddr()),
	).Elem().Set(reflect.ValueOf(info))

	return
}

func (c *Client) Dial() error {
	client := youtube.Client{
		HTTPClient: (&secure.TLS{}).HTTPClient(),
	}

	log.Printf("[YouTube] dial: %s", c.url.String())
	youtubeURL := c.url.String()
	if videoID, ok := strings.CutPrefix(c.url.Path, "/live/"); ok {
		youtubeURL = fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
	}

	video, err := client.GetVideo(youtubeURL)
	if err != nil {
		return err
	}
	log.Printf("[YouTube] video title: %s", video.Title)
	c.info.Title = video.Title

	if video.IsLiveNow {
		if err = setClientInfo(&client, &youtube.AndroidClient); err != nil {
			return fmt.Errorf("failed to configure live playback: %w", err)
		}
		if video, err = client.GetVideo(youtubeURL); err != nil {
			return err
		}

		hlsURL, err := url.Parse(video.HLSManifestURL)
		if err != nil {
			return err
		}
		c.hlsClient = hls.New(hlsURL)

		return c.hlsClient.Dial()
	}

	formats := video.Formats.Type("video/mp4").Type("avc1")
	if len(formats) == 0 {
		return errors.New("not found video formats")
	}
	log.Printf("[Youtube] video: %s (%s)", formats[0].MimeType, formats[0].QualityLabel)

	streamURL, err := client.GetStreamURL(video, &formats[0])
	if err != nil {
		return err
	}

	videoURL, err := url.Parse(streamURL)
	if err != nil {
		return err
	}

	formats = video.Formats.Type("audio/mp4").Type("mp4a")
	if len(formats) == 0 {
		return errors.New("not found audio formats")
	}
	log.Printf("[Youtube] audio: %s", formats[0].MimeType)

	streamURL, err = client.GetStreamURL(video, &formats[0])
	if err != nil {
		return err
	}

	audioURL, err := url.Parse(streamURL)
	if err != nil {
		return err
	}

	c.mp4Client = stream.NewMultiTrack(
		http.New(videoURL, func(r io.Reader) (stream.Demuxer, error) {
			return fmp4.NewDemuxer(r), nil
		}),
		http.New(audioURL, func(r io.Reader) (stream.Demuxer, error) {
			return fmp4.NewDemuxer(r), nil
		}),
	)

	return c.mp4Client.Dial()
}

func (c *Client) Close() {
	log.Print("[YouTube] close")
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
