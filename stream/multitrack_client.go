package stream

import (
	"context"
	"sync"
)

type MultiTrackClient struct {
	ctx         context.Context
	cancel      context.CancelFunc
	video       Client
	audio       Client
	signal      chan any
	packetQueue chan *Packet
	wg          sync.WaitGroup
}

func NewMultiTrack(video, audio Client) *MultiTrackClient {
	ctx, cancel := context.WithCancel(context.Background())
	return &MultiTrackClient{
		ctx:         ctx,
		cancel:      cancel,
		video:       video,
		audio:       audio,
		signal:      make(chan any, 1),
		packetQueue: make(chan *Packet),
	}
}

func (c *MultiTrackClient) Dial() error {
	if err := c.video.Dial(); err != nil {
		return err
	}

	if err := c.audio.Dial(); err != nil {
		return err
	}

	return nil
}

func (c *MultiTrackClient) Close() {
	c.video.Close()
	c.audio.Close()
	c.cancel()
	c.wg.Wait()
}

func (c *MultiTrackClient) Info() Info {
	info := c.video.Info()
	audioInfo := c.audio.Info()

	if info.Title == "" {
		info.Title = audioInfo.Title
	}
	if info.Icon == "" {
		info.Icon = audioInfo.Icon
	}

	return info
}

func (c *MultiTrackClient) CodecData() ([]Codec, error) {
	videoCodec, err := c.video.CodecData()
	if err != nil {
		return nil, err
	}

	audioCodec, err := c.audio.CodecData()
	if err != nil {
		return videoCodec, err
	}

	c.wg.Go(func() {
		for {
			select {
			case videoPacket := <-c.video.PacketQueue():
				select {
				case c.packetQueue <- videoPacket:
				case <-c.ctx.Done():
					return
				}
			case audioPacket := <-c.audio.PacketQueue():
				audioPacket.Idx += int8(len(videoCodec))
				select {
				case c.packetQueue <- audioPacket:
				case <-c.ctx.Done():
					return
				}
			case err := <-c.video.CloseCh():
				c.signal <- err
				return
			case err := <-c.audio.CloseCh():
				c.signal <- err
				return
			case <-c.ctx.Done():
				return
			}
		}
	})

	return append(videoCodec, audioCodec...), nil
}

func (c *MultiTrackClient) PacketQueue() <-chan *Packet {
	return c.packetQueue
}

func (c *MultiTrackClient) CloseCh() <-chan any {
	return c.signal
}

func (c *MultiTrackClient) Secure() (bool, bool, map[string]string) {
	return c.video.Secure()
}
