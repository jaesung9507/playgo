package route

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"path"

	"github.com/deepch/vdk/format/flv"
	"golang.org/x/net/publicsuffix"

	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/codec/h26x/h264"
	"github.com/jaesung9507/playgo/stream/codec/h26x/h265"
	"github.com/jaesung9507/playgo/stream/format/ts"
	"github.com/jaesung9507/playgo/stream/platform/cime"
	"github.com/jaesung9507/playgo/stream/platform/dailymotion"
	"github.com/jaesung9507/playgo/stream/platform/earthcam"
	"github.com/jaesung9507/playgo/stream/platform/ebs"
	"github.com/jaesung9507/playgo/stream/platform/goodshort"
	"github.com/jaesung9507/playgo/stream/platform/jtbc"
	"github.com/jaesung9507/playgo/stream/platform/kbs"
	"github.com/jaesung9507/playgo/stream/platform/kick"
	"github.com/jaesung9507/playgo/stream/platform/mbc"
	"github.com/jaesung9507/playgo/stream/platform/naver"
	"github.com/jaesung9507/playgo/stream/platform/obs"
	"github.com/jaesung9507/playgo/stream/platform/pandatv"
	"github.com/jaesung9507/playgo/stream/platform/peertube"
	"github.com/jaesung9507/playgo/stream/platform/popkontv"
	"github.com/jaesung9507/playgo/stream/platform/reelshort"
	"github.com/jaesung9507/playgo/stream/platform/sbs"
	"github.com/jaesung9507/playgo/stream/platform/tiktok"
	"github.com/jaesung9507/playgo/stream/platform/tvchosun"
	"github.com/jaesung9507/playgo/stream/platform/vimeo"
	"github.com/jaesung9507/playgo/stream/platform/youtube"
	"github.com/jaesung9507/playgo/stream/protocol/hls"
	"github.com/jaesung9507/playgo/stream/protocol/http"
	"github.com/jaesung9507/playgo/stream/protocol/whep"
	"github.com/jaesung9507/playgo/stream/vdk"
)

func getHTTPDemuxer(ext string) stream.GetNetworkDemuxerFunc {
	switch ext {
	case ".flv":
		return func(r io.Reader) (stream.Demuxer, error) { return vdk.ToDemuxer(flv.NewDemuxer(r)), nil }
	case ".ts":
		return func(r io.Reader) (stream.Demuxer, error) { return ts.NewDemuxer(r), nil }
	case ".h264", ".264":
		return func(r io.Reader) (stream.Demuxer, error) { return h264.NewDemuxer(r), nil }
	case ".h265", ".265", ".hevc":
		return func(r io.Reader) (stream.Demuxer, error) { return h265.NewDemuxer(r), nil }
	default:
		return nil
	}
}

func NewHTTPClient(ctx context.Context, parsedURL *url.URL) (stream.Client, error) {
	eTLDPlus1, err := publicsuffix.EffectiveTLDPlusOne(parsedURL.Hostname())
	if err != nil {
		log.Printf("[ROUTE] failed to get registrable domain (%s): %v", parsedURL.Host, err)
		eTLDPlus1 = parsedURL.Host
	}

	switch eTLDPlus1 {
	case "ci.me":
		return cime.New(parsedURL), nil
	case "kick.com":
		return kick.New(parsedURL), nil
	case "pandalive.co.kr":
		return pandatv.New(parsedURL), nil
	case "popkontv.com":
		return popkontv.New(parsedURL), nil
	case "sbs.co.kr":
		return sbs.New(parsedURL), nil
	case "kbs.co.kr":
		return kbs.New(parsedURL), nil
	case "imbc.com":
		return mbc.New(parsedURL), nil
	case "ebs.co.kr":
		return ebs.New(parsedURL), nil
	case "jtbc.co.kr":
		return jtbc.New(parsedURL), nil
	case "obs.co.kr", "obsnews.co.kr":
		return obs.New(parsedURL), nil
	case "tvchosun.com":
		return tvchosun.New(parsedURL), nil
	case "reelshort.com":
		return reelshort.New(parsedURL), nil
	case "goodshort.com":
		return goodshort.New(parsedURL), nil
	case "earthcam.com", "myearthcam.com":
		return earthcam.New(parsedURL), nil
	case "tiktok.com":
		return tiktok.New(parsedURL), nil
	case "naver.com":
		return naver.New(parsedURL), nil
	case "peertube.org":
		return peertube.New(parsedURL), nil
	case "dailymotion.com":
		return dailymotion.New(parsedURL), nil
	case "vimeo.com":
		return vimeo.New(parsedURL), nil
	case "youtube.com", "youtu.be", "youtubekids.com":
		return youtube.New(parsedURL), nil
	default:
		ext := path.Ext(parsedURL.Path)
		switch ext {
		case ".m3u8":
			return hls.New(parsedURL), nil
		case ".mp4":
			return http.NewMP4Client(parsedURL), nil
		default:
			if fn := getHTTPDemuxer(ext); fn != nil {
				return http.New(parsedURL, fn), nil
			}

			isPeerTube, err := CheckPeerTube(ctx, parsedURL)
			if errors.Is(err, context.Canceled) {
				return nil, err
			}
			if isPeerTube {
				return peertube.New(parsedURL), nil
			}

			isWHEP, err := CheckWHEP(ctx, parsedURL.String())
			if errors.Is(err, context.Canceled) {
				return nil, err
			}
			if isWHEP {
				return whep.New(parsedURL), nil
			}

			return nil, fmt.Errorf("unsupported http extension: %s", ext)
		}
	}
}
