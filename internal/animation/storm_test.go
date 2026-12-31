package animation

import (
	"bytes"
	"testing"
)

func TestWeaponContacts(t *testing.T) {
	const n = 192
	for i, action := range []string{"tap", "right", "middle"} {
		c := example(Storm, action, .13)
		a, b := make([]byte, n*n*4), make([]byte, n*n*4)
		render(a, n, c, 0)
		c.behavior.NoImpact = true
		render(b, n, c, 0)
		if bytes.Equal(a, b) {
			t.Fatal("missing lightning", action)
		}
		var halves [2]int
		for j := 0; j < len(a); j += 4 {
			if a[j] != b[j] {
				halves[(j/4%n)/(n/2)]++
			}
		}
		if i < 2 && halves[i] <= halves[1-i] || i == 2 && min(halves[0], halves[1]) < 50 {
			t.Fatal("wrong side", action, halves)
		}
		c.behavior.NoImpact = false
		c.behavior.NoTap = true
		render(a, n, c, 0)
		if !bytes.Equal(a, b) {
			t.Fatal("disabled impact", action)
		}
	}
}

func TestLiveCues(t *testing.T) {
	for _, speed := range []float64{180, 1200} {
		var a Animator
		a.Configure(Behavior{Pet: Storm})
		m := Sample(120, 200, 0, 0, 0, 0, 5000, 500, 1)
		count := 0
		for i := 0; i < 120; i++ {
			m.x += speed / 60
			event, _ := a.Update(m, 1./60, 96, "auto")
			if event == "stride" && speed == 180 || event == "dash" && speed == 1200 {
				count++
			}
		}
		if count < 1 || count > 5 {
			t.Fatal(speed, count)
		}
		for _, btn := range []int{1, 2, 4} {
			m.buttons = btn
			if event, _ := a.Update(m, 1./60, 96, "auto"); event != map[int]string{1: "axe", 2: "hammer", 4: "thunder"}[btn] {
				t.Fatal(event)
			}
			for i := 0; i < 6; i++ {
				a.Update(m, 1./60, 96, "auto")
			}
			if !a.c.showImpact() || a.c.hits(-1) != (btn != 2) || a.c.hits(1) != (btn != 1) {
				t.Fatal("weapon timing", btn)
			}
			m.buttons = 0
			a.Update(m, 1./60, 96, "auto")
		}
	}
}

func TestAxeEdgeLeads(t *testing.T) {
	for i := 0; i < 24; i++ {
		body := basis(tau * float64(i) / 24)
		a := axeGrip(body, 1, 0, 0, 0)
		edge, poll := a.at(-17.2, 0, 18), a.at(7, 0, 18)
		if edge.y-poll.y < 19 || edge.y < a.at(-11, 0, 33.6).y || edge.y < a.at(-11, 0, 2.4).y {
			t.Fatal("the cutting edge must land first", i)
		}
		if a.forward.dot(body.forward) < .90 || a.right.dot(body.right) < .3 {
			t.Fatal("shaft or blade reversed", i)
		}
	}
}
