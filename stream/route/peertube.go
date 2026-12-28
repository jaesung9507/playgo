package route

import (
	"context"
	"net/url"

	"github.com/jaesung9507/playgo/secure"
	"github.com/jaesung9507/playgo/stream/platform/peertube"
)

func CheckPeerTube(ctx context.Context, parsedURL *url.URL) (*peertube.Config, error) {
	if _, ok := peertube.ParseVideoPath(parsedURL.Path); !ok {
		return nil, nil
	}

	config, err := peertube.GetConfig(ctx, (&secure.TLS{}).HTTPClient(), parsedURL.Scheme, parsedURL.Host)
	if err != nil {
		return nil, err
	}

	if config.ServerVersion == "" || config.Instance.Name == "" {
		return nil, nil
	}

	return config, nil
}
