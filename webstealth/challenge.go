package webstealth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	challengeMessagePrefix = "webstealth-challenge:"
)

var challengeResults sync.Map

func HandleRawMessage(_ application.Window, message string, _ *application.OriginInfo) {
	rest, ok := strings.CutPrefix(message, challengeMessagePrefix)
	if !ok {
		return
	}
	token, html, ok := strings.Cut(rest, ":")
	if !ok {
		return
	}

	if ch, ok := challengeResults.Load(token); ok {
		select {
		case ch.(chan []byte) <- []byte(html):
		default:
		}
	}
}

func IsChallenge(body []byte) bool {
	switch {
	case isCloudflareTurnstileChallenge(body):
		return true
	case isSlardarWAFChallenge(body):
		return true
	}

	return false
}

func isCloudflareTurnstileChallenge(body []byte) bool {
	if !bytes.Contains(body, []byte(`id="turnstile-wrapper"`)) {
		return false
	}

	return bytes.Contains(body, []byte("challenges.cloudflare.com/turnstile")) &&
		bytes.Contains(body, []byte("Verify to continue"))
}

func isSlardarWAFChallenge(body []byte) bool {
	if !bytes.Contains(body, []byte("SlardarWAF")) {
		return false
	}

	return bytes.Contains(body, []byte(`id="wci"`)) && bytes.Contains(body, []byte(`id="cs"`))
}

func HandleChallenge(targetURL string) ([]byte, error) {
	app := application.Get()
	if app == nil {
		return nil, errors.New("failed to get wails application")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	token := uuid.NewString()
	htmlCh := make(chan []byte, 1)
	challengeResults.Store(token, htmlCh)
	defer challengeResults.Delete(token)

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Challenge",
		URL:   targetURL,
	})
	defer window.Close()

	var eventType events.WindowEventType
	switch runtime.GOOS {
	case "windows":
		eventType = events.Windows.WebViewNavigationCompleted
	case "darwin":
		eventType = events.Mac.WebViewDidFinishNavigation
	default:
		eventType = events.Linux.WindowLoadFinished
	}

	window.HandleMessage("wails:runtime:ready")
	window.OnWindowEvent(eventType, func(_ *application.WindowEvent) {
		window.ExecJS(fmt.Sprintf(`(function () {
			if (window.__playgoChallengeWatcher) return;
			window.__playgoChallengeWatcher = true;
			var observer = null;
			function send() {
				try {
					if (document.readyState !== "complete") return false;
					if (location.protocol !== "http:" && location.protocol !== "https:") return false;
					if (document.getElementById("turnstile-wrapper") || document.getElementById("challenge-running")) return false;
					if (document.getElementById("wci") || document.getElementById("cs")) return false;
					if (!window._wails || typeof window._wails.invoke !== "function") return false;
					if (window.__playgoChallengeSubmitted) return false;
					window.__playgoChallengeSubmitted = true;
					window._wails.invoke(%s + document.documentElement.outerHTML);
					if (observer) observer.disconnect();
					return true;
				} catch (e) { return false; }
			}
			if (send()) return;
			observer = new MutationObserver(send);
			observer.observe(document.documentElement, {childList: true, subtree: true, attributes: true});
			document.addEventListener("DOMContentLoaded", send);
			window.addEventListener("load", send);
			window.addEventListener("wails:runtime-config-ready", send);
			setTimeout(send, 250);
		})()`, fmt.Sprintf("%q", challengeMessagePrefix+token+":")))
	})
	window.OnWindowEvent(events.Common.WindowClosing, func(event *application.WindowEvent) {
		cancel()
	})

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("challenge canceled: %w", ctx.Err())
	case html := <-htmlCh:
		return html, nil
	}
}
