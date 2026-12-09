package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/jaesung9507/playgo/stream"
	"github.com/jaesung9507/playgo/stream/format/fmp4"
	"github.com/jaesung9507/playgo/stream/route"
)

//wails:internal
type PlayerSession struct {
	client stream.Client
	muxer  *fmp4.Muxer
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

//wails:internal
type playerSessions struct {
	sessions map[string]*PlayerSession
	lock     sync.Mutex
}

func (s *playerSessions) Get(id string) *PlayerSession {
	s.lock.Lock()
	defer s.lock.Unlock()
	return s.sessions[id]
}

func (s *playerSessions) Pop(id string) *PlayerSession {
	s.lock.Lock()
	defer s.lock.Unlock()
	session := s.sessions[id]
	delete(s.sessions, id)
	return session
}

func (s *playerSessions) Push(id string, session *PlayerSession) {
	s.lock.Lock()
	s.sessions[id] = session
	s.lock.Unlock()
}

type PlayerService struct {
	app      *application.App
	ctx      context.Context
	sessions playerSessions
}

func NewPlayerService(app *application.App) *PlayerService {
	return &PlayerService{
		app:      app,
		sessions: playerSessions{sessions: make(map[string]*PlayerSession)},
	}
}

func (s *PlayerService) Window() application.Window {
	w, _ := s.app.Window.Get("player")
	return w
}

func (s *PlayerService) SetAlwaysOnTop(b bool) {
	s.Window().SetAlwaysOnTop(b)
}

func (s *PlayerService) OpenFile() string {
	pattern := route.SupportedFilePatterns()
	filePath, err := s.app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title: "Open File",
		Filters: []application.FileFilter{
			{
				DisplayName: fmt.Sprintf("Videos (%s)", pattern),
				Pattern:     pattern,
			},
		},
	}).PromptForSingleSelection()
	if err != nil {
		s.MsgBox(err.Error())
		return ""
	}

	if len(filePath) > 0 {
		fileURL := url.URL{Scheme: "file", Path: filepath.ToSlash(filePath)}
		switch runtime.GOOS {
		case "windows":
			fileURL.Path = "/" + fileURL.Path
		}
		filePath = fileURL.String()
	}

	return filePath
}

func (s *PlayerService) Quit() {
	s.app.Quit()
}

func (s *PlayerService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	s.ctx = ctx

	if screens := s.app.Screen.GetAll(); len(screens) > 0 {
		primaryScreen := s.app.Screen.GetPrimary()
		if primaryScreen == nil {
			primaryScreen = screens[0]
		}

		var width, height int
		if primaryScreen.Size.Width >= primaryScreen.Size.Height {
			width = min(int(float64(primaryScreen.Size.Width)*0.5), 1024)
		} else {
			width = min(int(float64(primaryScreen.Size.Height)*0.5), 1024)
		}
		height = int(float64(width) * 0.75)

		s.Window().SetSize(width, height)
		s.Window().Center()
	}

	s.app.Event.On("OnUpdateEnd", func(event *application.CustomEvent) {
		if id, _ := event.Data.(string); id != "" {
			if ss := s.sessions.Get(id); ss != nil {
				ss.wg.Add(1)
				go s.streamLoop(id, ss)
			}
		}
	})

	return nil
}

func (s *PlayerService) MsgBox(msg string) {
	s.app.Dialog.Info().
		SetTitle("PlayGo").
		SetMessage(msg).
		Show()
}

func (s *PlayerService) CloseStream(id string) {
	if ss := s.sessions.Pop(id); ss != nil {
		ss.cancel()
		ss.wg.Wait()
		if ss.client != nil {
			ss.client.Close()
		}
	}
}

func (s *PlayerService) streamLoop(id string, ss *PlayerSession) {
	defer func() {
		ss.wg.Done()
		s.app.Event.Emit("OnStreamStop", id)
	}()

	for {
		select {
		case <-ss.ctx.Done():
			return
		case <-ss.client.CloseCh():
			return
		case packet := <-ss.client.PacketQueue():
			switch runtime.GOOS {
			case "linux":
				packet.CompositionTime = 0
			}

			if buf, _ := ss.muxer.WritePacket(*packet); buf != nil {
				s.app.Event.Emit("OnFrame", id, buf)
			}
		}
	}
}

func (s *PlayerService) PlayStream(id string, url string) (result bool) {
	ss := &PlayerSession{}
	ss.ctx, ss.cancel = context.WithCancel(s.ctx)
	ss.wg.Add(1)
	s.sessions.Push(id, ss)

	defer func() {
		ss.wg.Done()
		if !result {
			s.CloseStream(id)
		}
	}()

	client, err := route.NewClient(ss.ctx, url)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.app.Event.Emit("OnError", id, err.Error())
		}
		return false
	}
	ss.client = client

	if err = stream.Dial(ss.ctx, ss.client); err != nil {
		if !errors.Is(err, context.Canceled) {
			s.app.Event.Emit("OnError", id, err.Error())
		}
		return false
	}

	s.app.Event.Emit("OnInfo", id, ss.client.Info())

	codecData, err := stream.CodecData(ss.ctx, ss.client)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.app.Event.Emit("OnError", id, err.Error())
		}
		return false
	}

	if len(codecData) <= 0 {
		s.app.Event.Emit("OnError", id, "not found codec info")
		return false
	}

	ss.muxer = fmp4.NewMuxer()
	meta, init, err := ss.muxer.WriteHeader(codecData)
	if err != nil {
		s.app.Event.Emit("OnError", id, err.Error())
		return false
	}

	secured, trusted, secureInfo := ss.client.Secure()
	s.app.Event.Emit("OnSecureInfo", id, secured, trusted, secureInfo)
	s.app.Event.Emit("OnInit", id, meta, init)

	return true
}
