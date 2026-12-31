package main

import (
	"context"
	"flag"
	"fmt"
	"miustep/internal/animation"
	"miustep/internal/audio"
	"miustep/internal/update"
	"os"
	"runtime"
	"time"
)

func init() { runtime.LockOSThread() }

var size = flag.Int("size", 96, "canvas width in points (64..184)")
var coatID = flag.Int("coat", 0, "0 calico, 1 apricot, 2 lilac")
var stop = flag.Duration("duration", 0, "quit after a short trial, e.g. 20s")

var loginRun = flag.Bool("login", false, "start without onboarding")
var headless = flag.Bool("no-open", false, "print local settings URL instead of launching browser")
var helper = flag.Bool("cursor-guard", false, "internal cursor watchdog")

var updates *update.Service
var readyID string

func main() {
	finish := flag.String("finish-update", "", "internal update handoff")
	png := flag.String("preview", "", "save sample poses as PNG")
	focus := flag.String("follow-demo", "", "write 960x480 RGBA frames for one pet ID")
	roll := flag.Bool("roll-demo", false, "write 1280x320 RGBA roll and joint comparison frames")
	speed := flag.Bool("speed-demo", false, "write 960x480 RGBA speed comparison frames")
	video := flag.Bool("demo", false, "write 960x480 RGBA frames to stdout")
	flag.Parse()
	if *finish != "" {
		update.Finish(*finish, flag.Arg(0))
		return
	}
	readyID = os.Getenv("MIUSTEP_READY")
	os.Unsetenv("MIUSTEP_READY")
	if *size < 64 || *size > 184 || *coatID < 0 || *coatID >= animation.PaletteCount() {
		fmt.Fprintln(os.Stderr, "Check -size or -coat")
		os.Exit(2)
	}
	if *png != "" {
		animation.Preview(*png)
		return
	}
	if *focus != "" {
		pet := animation.Species(*focus)
		if !pet.Valid() {
			fmt.Fprintln(os.Stderr, "Unknown pet")
			os.Exit(2)
		}
		animation.FollowDemo(pet)
		return
	}
	if *roll {
		animation.RollDemo()
		return
	}
	if *speed {
		animation.SpeedDemo()
		return
	}
	if *video {
		animation.Demo()
		return
	}
	if *helper {
		cursorGuard()
		return
	}
	first := loadSettings()
	prefs := *preferences.Load()
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "size":
			prefs.Size = *size
		case "coat":
			prefs.Coat = *coatID
		}
	})
	preferences.Store(&prefs)
	*size = prefs.Size
	*coatID = prefs.Coat
	if dir := update.Directory(); dir != "" {
		updates = update.New(dir)
	}
	defer controls()()
	if settingsURL == "" {
		return
	}
	release, ok := instance()
	if !ok {
		return
	}
	defer release()
	if updates != nil && !*headless && *stop == 0 {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go updates.Run(ctx, func() bool { return preferences.Load().AutoUpdates })
	}
	if *headless {
		fmt.Println(settingsURL)
	} else if *stop == 0 && !*loginRun && (runtime.GOOS == "darwin" || first && runtime.GOOS == "windows") {
		showSettings()
	}
	defer audio.Silence()
	run()
}

type engine struct {
	actor              animation.Animator
	x, y               float64
	buf                []byte
	start, last, paint time.Time
	frames             int
	timing             metrics
	staticPrefs        *Settings
	staticLeft         bool
	staticCoat         int
}

func (e *engine) frame(m animation.Input, n int, logical float64, palette int) ([]byte, bool) {
	now := time.Now()
	if e.start.IsZero() {
		e.start = now
		e.last = now
	}
	if *stop > 0 && now.Sub(e.start) >= *stop {
		e.timing.report(e.frames)
		return nil, true
	}
	dt := now.Sub(e.last).Seconds()
	e.last = now
	s := preferences.Load()
	behavior := s.Behavior
	behavior.Still = s.QuietMotion
	e.actor.Configure(behavior)
	event, idle := e.actor.Update(m, dt, logical, s.Position)
	motionCue := event == "roll" || event == "drag" || event == "drop" || event == "dash" || event == "stride" || event == "rattle"
	if s.Sound && event != "" && (!motionCue || s.MotionSound) {
		if event == "meow" {
			switch s.Pet {
			case animation.Storm:
				event = "roar"
			case animation.Golden:
				event = "bark"
			case animation.Shiba:
				event = "woof"
			case animation.Rabbit:
				event = "chirp"
			case animation.Shorthair:
				event = "mew"
			}
		}
		if s.Pet != animation.Bobtail && s.Pet != animation.Shorthair && event == "purr" {
			event = "breath"
		}
		audio.Play(event, s.Volume)
	}
	e.x, e.y = e.actor.Center()
	since := now.Sub(e.paint)
	// Continue sampling input and the recovery heartbeat on every tick.
	// Only throttle painting. A new input resets idle before this gate.
	if len(e.buf) == n*n*4 && (idle > 6.5 && since < time.Second/6 || idle > .7 && since < time.Second/24) {
		return nil, false
	}
	// Settings are immutable snapshots. In reduced motion mode, reuse
	// the premultiplied image while still moving the native window every tick.
	if s.QuietMotion && e.staticPrefs == s && e.staticLeft == e.actor.QuietLeft() && e.staticCoat == palette && len(e.buf) == n*n*4 {
		e.presented(now, dt, idle)
		return e.buf, false
	}
	e.staticPrefs = nil
	if s.QuietMotion {
		e.staticPrefs, e.staticLeft, e.staticCoat = s, e.actor.QuietLeft(), palette
	}
	if len(e.buf) != n*n*4 {
		e.buf = make([]byte, n*n*4)
	}
	e.actor.Draw(e.buf, n, palette, s.QuietMotion)
	if s.Opacity < 100 {
		for i, b := range e.buf {
			e.buf[i] = byte((int(b)*s.Opacity + 50) / 100)
		}
	}
	e.presented(now, dt, idle)
	return e.buf, false
}
func (e *engine) presented(now time.Time, dt, idle float64) {
	if *stop > 0 {
		e.timing.record(dt, time.Since(now), idle)
	}
	e.paint = now
	e.frames++
	if readyID != "" && e.frames == 2 {
		update.Ready(readyID)
		readyID = ""
	}
}
