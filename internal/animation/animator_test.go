package animation

import (
	"bytes"
	"testing"
)

func TestTransitionEvents(t *testing.T) {
	var a Animator
	m := Sample(400, 240, 0, 0, 0, 0, 800, 600, 1)
	counts := map[string]int{}
	for i := 0; i < 480; i++ {
		event, _ := a.Update(m, 1./60, 96, "auto")
		counts[event]++
	}
	if counts["purr"] != 1 {
		t.Fatal(counts)
	}
	m.x++
	if event, _ := a.Update(m, 1./60, 96, "auto"); event != "meow" {
		t.Fatal(event)
	}
	m.buttons = 1
	for i := 0; i < 60; i++ {
		event, _ := a.Update(m, 1./60, 96, "auto")
		counts[event]++
	}
	if counts["tap"] != 1 {
		t.Fatal(counts)
	}
	a.c.orientation = facing(1.25)
	b, c := make([]byte, 96*96*4), make([]byte, 96*96*4)
	a.Draw(b, 96, 0, true)
	a.c.spin = .3
	a.c.dizzy = .9
	a.Draw(c, 96, 0, true)
	if !bytes.Equal(b, c) {
		t.Fatal("reduced motion")
	}
}

func TestPetCallGesture(t *testing.T) {
	for _, pet := range []Species{Bobtail, Shorthair, Golden, Shiba, Rabbit} {
		var a Animator
		a.Configure(Behavior{Pet: pet})
		input := Sample(300, 200, 0, 0, 0, 0, 800, 640, 1)
		for i, b := range []int{1, 0, 1, 1, 0, 4, 4, 0} {
			input.buttons = b
			got, _ := a.Update(input, .04, 96, "auto")
			if (got == "meow") != (i == 2 || i == 5) {
				t.Fatal(pet, i, got)
			}
		}
	}
}

func TestSlowNapClock(t *testing.T) {
	var a Animator
	m := Sample(200, 300, 0, 0, 0, 0, 800, 600, 1)
	for range 180 {
		a.Update(m, 1./24, 96, "auto")
	}
	before := a.c.t
	for range 12 {
		if event, _ := a.Update(m, 1./6, 96, "auto"); event != "" {
			t.Fatal("replayed sound during nap", event)
		}
	}
	if d := a.c.t - before; d < 1.999 || d > 2.001 {
		t.Fatal("breathing lost time", d)
	}
	m.buttons = 1
	if cue, idle := a.Update(m, 1./6, 96, "auto"); idle != 0 || cue != "meow" || a.c.tap != tapDuration {
		t.Fatal("missed first tap after nap", cue, idle, a.c.tap)
	}
}
