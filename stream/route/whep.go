package route

import (
	"context"
	"net/http"
	"strings"

	"github.com/jaesung9507/playgo/secure"
)

func CheckWHEP(ctx context.Context, rawURL string) (bool, error) {
	if strings.Contains(strings.ToLower(rawURL), "/whep/") {
		return true, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodOptions, rawURL, nil)
	if err != nil {
		return false, err
	}

	resp, err := (&secure.TLS{}).HTTPClient().Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	acceptPost := strings.ToLower(resp.Header.Get("Accept-Post"))
	return strings.Contains(acceptPost, "application/sdp"), nil
}
