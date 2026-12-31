package fmp4

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math"
	"slices"
	"time"

	"github.com/bluenviron/mediacommon/v2/pkg/formats/fmp4"
	"github.com/bluenviron/mediacommon/v2/pkg/formats/mp4/codecs"

	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/codec/aac"
	"github.com/jaesung9507/playgo/stream/codec/h26x/h264"
	"github.com/jaesung9507/playgo/stream/codec/h26x/h265"
)

type track struct {
	init    *fmp4.InitTrack
	samples []*fmp4.Sample
	dts     uint64
}

type Demuxer struct {
	r      io.Reader
	tracks []*track
}

func NewDemuxer(r io.Reader) *Demuxer {
	return &Demuxer{r: r}
}

func readBox(r io.Reader) ([]byte, string, error) {
	header := make([]byte, 8)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, "", err
	}

	boxType := string(header[4:])
	size := uint64(binary.BigEndian.Uint32(header))

	if size == 1 {
		ext := make([]byte, 8)
		if _, err := io.ReadFull(r, ext); err != nil {
			return nil, "", err
		}
		header = append(header, ext...)
		size = binary.BigEndian.Uint64(ext)
	}

	if size < uint64(len(header)) || size > math.MaxInt {
		return nil, "", fmt.Errorf("invalid %s box size: %d", boxType, size)
	}

	box := make([]byte, size)
	copy(box, header)
	if _, err := io.ReadFull(r, box[len(header):]); err != nil {
		return nil, "", err
	}

	return box, boxType, nil
}

func (d *Demuxer) CodecData() ([]stream.Codec, error) {
	var initData bytes.Buffer
	for {
		box, boxType, err := readBox(d.r)
		if err != nil {
			return nil, err
		}

		initData.Write(box)
		if boxType == "moov" {
			break
		}
	}

	init := &fmp4.Init{}
	if err := init.Unmarshal(bytes.NewReader(initData.Bytes())); err != nil {
		return nil, err
	}

	result := make([]stream.Codec, len(init.Tracks))
	d.tracks = make([]*track, len(init.Tracks))
	for i, t := range init.Tracks {
		log.Printf("[fMP4] on track %d: %T", i, t.Codec)
		d.tracks[i] = &track{init: t}
		switch codec := t.Codec.(type) {
		case *codecs.H264:
			result[i] = &h264.Codec{SPS: codec.SPS, PPS: codec.PPS}
			log.Printf("[fMP4] track %d: H264 codec ready", i)

		case *codecs.H265:
			result[i] = &h265.Codec{VPS: codec.VPS, SPS: codec.SPS, PPS: codec.PPS}
			log.Printf("[fMP4] track %d: H265 codec ready", i)

		case *codecs.MPEG4Audio:
			asc, err := codec.Config.Marshal()
			if err != nil {
				return nil, err
			}

			result[i] = &aac.Codec{ASC: asc, Config: codec.Config}
			log.Printf("[fMP4] track %d: AAC codec ready", i)

		default:
			return nil, fmt.Errorf("unsupported codec: %T", codec)
		}
	}

	return result, nil
}

func (d *Demuxer) ReadPacket() (stream.Packet, error) {
	if d.tracks == nil {
		return stream.Packet{}, fmt.Errorf("codec data not initialized")
	}

	for {
		idx := -1
		var ts time.Duration
		for i, t := range d.tracks {
			if len(t.samples) == 0 {
				continue
			}

			trackTime := time.Duration(t.dts) * time.Second / time.Duration(t.init.TimeScale)
			if idx < 0 || trackTime < ts {
				idx = i
				ts = trackTime
			}
		}

		if idx >= 0 {
			t := d.tracks[idx]
			s := t.samples[0]
			t.samples = t.samples[1:]

			t.dts += uint64(s.Duration)

			return stream.Packet{
				Idx:             int8(idx),
				IsKeyFrame:      !s.IsNonSyncSample,
				Time:            ts,
				CompositionTime: time.Duration(s.PTSOffset) * time.Second / time.Duration(t.init.TimeScale),
				Data:            s.Payload,
			}, nil
		}

		var fragment []byte
		for {
			box, boxType, err := readBox(d.r)
			if err != nil {
				return stream.Packet{}, err
			}

			if fragment == nil {
				if boxType != "moof" {
					continue
				}
			} else if boxType == "moof" {
				return stream.Packet{}, fmt.Errorf("unexpected moof before mdat")
			}

			fragment = append(fragment, box...)
			if boxType == "mdat" {
				break
			}
		}

		var parts fmp4.Parts
		if err := parts.Unmarshal(fragment); err != nil {
			return stream.Packet{}, err
		}

		for _, part := range parts {
			for _, pt := range part.Tracks {
				i := slices.IndexFunc(d.tracks, func(t *track) bool { return t.init.ID == pt.ID })
				if i >= 0 {
					d.tracks[i].samples = append(d.tracks[i].samples, pt.Samples...)
					d.tracks[i].dts = pt.BaseTime
				}
			}
		}
	}
}
