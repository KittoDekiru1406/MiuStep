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

const (
	// Hidden desktops need to service shortcuts and settings, but have no
	// sprite or replacement pointer to track.
	desktopTick = time.Second / 60
	hiddenTick  = time.Second / 12
	restAfter   = .7
	napAfter    = 6.5
)

type engine struct {
	rules              focusRules
	actor              animation.Animator
	clock              poseClock
	moveOnly           bool
	replayed           bool
	nap                *sleepLoop
	lastLogical        float64
	lastPalette        int
	x, y               float64
	paintX, paintY     float64
	buf                []byte
	start, last, paint time.Time
	frames             int
	timing             metrics
	idle               float64
	paced              bool
	lastPrefs          *Settings
	staticPrefs        *Settings
	staticLeft         bool
	staticCoat         int
}

// A remapped or exposed native window can lose its pixels even when
// the current pose is unchanged. Force a presentation, keeping the artwork.
func (e *engine) invalidate() {
	e.nap = nil
	e.paint = time.Time{}
	e.clock.next = time.Time{}
	e.moveOnly, e.replayed = false, false
	e.timing.reset()
}

func (e *engine) frame(m animation.Input, n int, logical float64, palette int) ([]byte, bool) {
	return e.frameAt(time.Now(), m, n, logical, palette)
}

func (e *engine) frameAt(now time.Time, m animation.Input, n int, logical float64, palette int) ([]byte, bool) {
	if diagnostics.until.Load() > now.UnixNano() {
		defer recordWork(now)
	}
	if e.start.IsZero() {
		e.start = now
		e.last = now
	}
	if *stop > 0 && now.Sub(e.start) >= *stop {
		e.timing.report(e.frames)
		return nil, true
	}
	e.moveOnly, e.replayed = false, false
	dt := now.Sub(e.last).Seconds()
	e.last = now
	s := preferences.Load()
	behavior := s.Behavior
	behavior.Still = s.QuietMotion
	e.actor.Configure(behavior)
	event, idle := e.actor.Update(m, dt, logical, s.Position)
	e.idle = idle
	if idle > restAfter {
		e.timing.lastSubmit = time.Time{}
	}
	if *stop > 0 {
		e.timing.tick(now, idle)
	}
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
		audio.Play(event, s.CueVolume(event))
	}
	e.x, e.y = e.actor.Center()
	since := now.Sub(e.paint)
	// Continue sampling input and the recovery heartbeat on every tick.
	// Only throttle painting. A new input resets idle before this gate.
	same := !e.paint.IsZero() && e.lastPrefs == s && len(e.buf) == n*n*4 && e.lastLogical == logical && e.lastPalette == palette
	// A display boundary can change without a change in pointer position.
	if idle <= napAfter || s.QuietMotion || n > maxSleepSide {
		e.nap = nil
	} else if !same || e.nap == nil || m != e.nap.sample {
		// Let the rig settle again after a display or settings change.
		e.nap = &sleepLoop{sample: m, start: idle + 1.5}
	}
	if !e.paced && same && (idle > napAfter && since < time.Second/4 || idle > restAfter && since < time.Second/24) {
		return nil, false
	}
	e.lastPrefs, e.lastLogical, e.lastPalette = s, logical, palette
	// Settings are immutable snapshots. In reduced motion mode, reuse
	// the premultiplied image and move the native window as needed.
	if s.QuietMotion && e.staticPrefs == s && e.staticLeft == e.actor.QuietLeft() && e.staticCoat == palette && len(e.buf) == n*n*4 {
		// A stationary static sprite needs no copy or compositor update.
		// Always send the second frame for the updater readiness handshake.
		e.moveOnly = same && e.frames >= 2
		if e.moveOnly && e.x == e.paintX && e.y == e.paintY {
			return nil, false
		}
		e.presented(now)
		return e.buf, false
	}
	if !s.QuietMotion {
		rate := e.clock.frequency(s.Performance, now)
		force := !same || e.frames < 2 || e.actor.NeedsFreshPose() || (event != "" && event != "stride" && event != "dash")
		if !e.clock.due(now, rate, force) {
			e.moveOnly = true
			e.presented(now)
			return e.buf, false
		}
	}
	e.staticPrefs = nil
	if s.QuietMotion {
		e.staticPrefs, e.staticLeft, e.staticCoat = s, e.actor.QuietLeft(), palette
	}
	if len(e.buf) != n*n*4 {
		e.buf = make([]byte, n*n*4)
	}
	var save *sleepFrame
	if e.nap != nil && idle >= e.nap.start {
		index := e.nap.next
		e.nap.next = (index + 1) % len(e.nap.frames)
		save = &e.nap.frames[index]
		if save.pixels != nil {
			save.restore(e.buf, n)
			e.replayed = true
			e.presented(now)
			return e.buf, false
		}
		if index == 0 {
			e.nap.start = idle
		}
		e.actor.DrawSleepFrame(e.buf, n, palette, e.nap.start, index)
	} else {
		e.actor.Draw(e.buf, n, palette, s.QuietMotion)
	}
	if s.Opacity < 100 {
		applyOpacity(e.buf, s.Opacity)
	}
	if save != nil {
		save.capture(e.buf, n)
	}
	e.presented(now)
	return e.buf, false
}
func (e *engine) presented(now time.Time) {
	if *stop > 0 {
		e.timing.paint(now, time.Since(now))
	}
	e.paintX, e.paintY = e.x, e.y
	e.paint = now
	e.frames++
	if readyID != "" && e.frames == 2 {
		update.Ready(readyID)
		readyID = ""
	}
}

// The renderer produces premultiplied BGRA. Scale all four channels
// identically and leave fully transparent margins untouched.
func applyOpacity(pixels []byte, percent int) {
	var scaled [256]byte
	for i := range scaled {
		scaled[i] = byte((i*percent + 50) / 100)
	}
	for len(pixels) >= 4 {
		if pixels[3] != 0 {
			pixels[0] = scaled[pixels[0]]
			pixels[1] = scaled[pixels[1]]
			pixels[2] = scaled[pixels[2]]
			pixels[3] = scaled[pixels[3]]
		}
		pixels = pixels[4:]
	}
}
