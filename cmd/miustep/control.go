package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"miustep/internal/animation"
	"miustep/internal/audio"
	"miustep/internal/ui"
	"miustep/internal/update"
	"net"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

var settingsURL string
var rendering = make(chan struct{}, 1)

// Only one encoder can borrow the backing store. Release the idle buffer to
// the collector after a short burst of pet or action changes.
var previewMemory struct {
	sync.Mutex
	buf     *animation.SheetBuffer
	timer   *time.Timer
	expires time.Time
}

func borrowSheet() *animation.SheetBuffer {
	previewMemory.Lock()
	defer previewMemory.Unlock()
	b := previewMemory.buf
	previewMemory.buf = nil
	if b == nil {
		b = new(animation.SheetBuffer)
	}
	return b
}
func returnSheet(b *animation.SheetBuffer) {
	previewMemory.Lock()
	defer previewMemory.Unlock()
	previewMemory.buf = b
	previewMemory.expires = time.Now().Add(4 * time.Second)
	if previewMemory.timer == nil {
		previewMemory.timer = time.AfterFunc(4*time.Second, expireSheet)
	}
}
func expireSheet() {
	previewMemory.Lock()
	if delay := time.Until(previewMemory.expires); delay > 0 {
		previewMemory.timer.Reset(delay)
		previewMemory.Unlock()
		return
	}
	// A busy encoder owns the buffer until returnSheet starts another timer.
	// Release large temporary sheets after the last interaction. The idle
	// desktop allocates too little for a prompt heap collection on its own.
	release := previewMemory.buf != nil && previewMemory.buf.Large()
	previewMemory.buf = nil
	previewMemory.timer = nil
	previewMemory.Unlock()
	if release {
		debug.FreeOSMemory()
	}
}

var guardFailure atomicFlag

type atomicFlag struct {
	sync.Mutex
	reason string
}

func (f *atomicFlag) set(s string) { f.Lock(); f.reason = s; f.Unlock() }
func (f *atomicFlag) get() string  { f.Lock(); defer f.Unlock(); return f.reason }
func controls() func() {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return func() {}
	}
	var key [24]byte
	if _, err = rand.Read(key[:]); err != nil {
		panic(err)
	}
	origin := "http://" + l.Addr().String()
	token := hex.EncodeToString(key[:])
	settingsURL = origin + "/#" + token
	srv := http.Server{ReadTimeout: 4 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 12 * time.Second, MaxHeaderBytes: 8192, Handler: handler(origin, token)}
	go srv.Serve(l)
	return func() { srv.Close() }
}
func handler(origin, token string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src blob:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if "http://"+r.Host != origin {
			w.WriteHeader(403)
			return
		}
		if r.Method == "GET" {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			switch r.URL.Path {
			case "/app.js":
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
				w.Write([]byte(`"use strict"; const translations = `))
				if preferences.Load().Language == "vi" {
					w.Write(ui.Vietnamese)
				} else {
					w.Write([]byte("{}"))
				}
				w.Write([]byte(";\n"))
				w.Write(ui.App)
			case "/samples.js":
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
				w.Write(ui.Samples)
			case "/motion.js":
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
				w.Write(ui.Motion)
			case "/settings.js":
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
				w.Write(ui.Script)
			case "/theme.css":
				w.Header().Set("Content-Type", "text/css; charset=utf-8")
				w.Write(ui.Theme)
			case "/":
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Write(ui.Page)
			default:
				http.NotFound(w, r)
			}
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != origin || r.Header.Get("X-Miu") != token {
			w.WriteHeader(403)
			return
		}
		s := *preferences.Load()
		if name, ok := strings.CutPrefix(r.URL.Path, "/sample/"); ok {
			data := audio.Sample(name, s.CueVolume(name))
			if data == nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "audio/wav")
			w.Write(data)
			return
		}
		switch r.URL.Path {
		case "/save":
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&s) != nil || !s.Valid() {
				w.WriteHeader(400)
				return
			}
			if err := change(func(p *Settings) { *p = s }); err != nil {
				w.WriteHeader(500)
				return
			}
		case "/reset":
			if change(func(p *Settings) { *p = defaults }) != nil {
				w.WriteHeader(500)
				return
			}
			pause(false)
		case "/performance":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(readHealth())
			return
		case "/focus":
			switch r.URL.Query().Get("minutes") {
			case "15":
				pauseFor(true, 15*time.Minute)
			case "30":
				pauseFor(true, 30*time.Minute)
			case "60":
				pauseFor(true, time.Hour)
			default:
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		case "/resume":
			pause(false)
		case "/pause":
			pause(!paused.Load())
		case "/quit":
			pause(true)
			quitting.Store(true)
		case "/replace":
			if !hotkeyOK.Load() || hidden() || runtime.GOOS == "windows" {
				w.WriteHeader(409)
				return
			}
			guardFailure.set("")
			replacing.Store(true)
			if hidden() {
				replacing.Store(false)
			}
		case "/restore":
			// Recovery must remain available after losing the shortcut, a
			// failed heartbeat, or a restore in another settings window.
			replacing.Store(false)
		case "/mute":
			audio.Silence()
			if change(func(p *Settings) { p.Sound = false }) != nil {
				w.WriteHeader(500)
				return
			}
		case "/preview":
			q := r.URL.Query()
			pet := animation.Species(q.Get("pet"))
			action := q.Get("action")
			coat, err := strconv.Atoi(q.Get("coat"))
			if !pet.Valid() || !slices.Contains(animation.Actions, action) || err != nil || coat < 0 || coat >= animation.PaletteCount() {
				w.WriteHeader(400)
				return
			}
			select {
			case rendering <- struct{}{}:
				defer func() { <-rendering }()
			case <-r.Context().Done():
				return
			}
			view := animation.View{Portrait: q.Get("portrait") == "1", Draft: q.Get("draft") == "1", Still: q.Get("still") == "1", Reverse: q.Get("facing") == "right", NoImpact: q.Get("impact") == "0", Bones: q.Get("bones") == "1"}
			for key, target := range map[string]*int{"angle": &view.Angle, "frame": &view.Frame, "direction": &view.Direction} {
				if q.Has(key) {
					*target, err = strconv.Atoi(q.Get(key))
					if err != nil {
						w.WriteHeader(400)
						return
					}
				}
			}
			buffer := borrowSheet()
			defer returnSheet(buffer)
			w.Header().Set("Content-Type", "image/png")
			// A disconnected client or a failed write stops subsequent strips.
			// Only invalid views can trigger a response before streaming.
			if err := buffer.EncodePNG(r.Context(), w, pet, coat, action, view); err == animation.ErrInvalidView {
				w.WriteHeader(http.StatusBadRequest)
			}
			return
		case "/updates/check", "/updates/download", "/updates/cancel", "/updates/reveal", "/updates/install":
			if updates == nil {
				w.WriteHeader(409)
				return
			}
			ok := true
			switch r.URL.Path {
			case "/updates/check":
				ok = updates.Check()
			case "/updates/download":
				ok = updates.Download()
			case "/updates/cancel":
				updates.Cancel()
			case "/updates/reveal":
				ok = updates.Reveal()
			case "/updates/install":
				ok = updates.Install(r.URL.Query().Get("version"))
				if ok {
					pause(true)
					defer quitting.Store(true)
				}
			}
			if !ok {
				w.WriteHeader(409)
				return
			}
		case "/state":
		default:
			w.WriteHeader(404)
			return
		}
		var status update.Status
		if updates != nil {
			status = updates.State()
		}
		failed := audio.Failed()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"update": status, "prefs": preferences.Load(), "os": runtime.GOOS,
			"paused": paused.Load(), "focusMinutes": pauseMinutes(), "excluded": ruleHidden.Load(),
			"replace": replacing.Load(), "key": hotkeyOK.Load(),
			"error": guardFailure.get(), "audio": failed,
		})
	}
}
