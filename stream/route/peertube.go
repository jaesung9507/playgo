package route

import (
	"context"
	"net/url"

	"github.com/jaesung9507/playgo/secure"
	"github.com/jaesung9507/playgo/stream/platform/peertube"
)

func CheckPeerTube(ctx context.Context, parsedURL *url.URL) (bool, error) {
	if _, ok := peertube.ParseVideoPath(parsedURL.Path); !ok {
		return false, nil
	}

	config, err := peertube.GetConfig(ctx, (&secure.TLS{}).HTTPClient(), parsedURL.Scheme, parsedURL.Host)
	if err != nil {
		return false, err
	}

	return config.ServerVersion != "" && config.Instance.Name != "", nil
}
