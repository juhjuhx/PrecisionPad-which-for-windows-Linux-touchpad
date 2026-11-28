package main

import (
	"math"
	"testing"
	"time"
)

func TestProfileValidation(t *testing.T) {
	p := defaults()
	if err := p.validate(); err != nil {
		t.Fatal(err)
	}
	p.Speed = 101
	if p.validate() == nil {
		t.Fatal("invalid speed accepted")
	}
	p = defaults()
	p.Gain = math.NaN()
	if p.validate() == nil {
		t.Fatal("NaN accepted")
	}
}
func TestDragLifecycle(t *testing.T) {
	p := defaults()
	p.Threshold = 3
	p.Grace = 120
	d := dragState{}
	now := time.Now()
	if a := d.frame(now, 3, 0, 0, p); a.Down {
		t.Fatal("touch must not click")
	}
	if a := d.frame(now.Add(10*time.Millisecond), 3, 1, 0, p); a.Down {
		t.Fatal("noise")
	}
	if a := d.frame(now.Add(20*time.Millisecond), 3, 5, 0, p); !a.Down {
		t.Fatal("must start")
	}
	if a := d.frame(now.Add(30*time.Millisecond), 3, 7, 0, p); a.DX <= 0 {
		t.Fatal("must move")
	}
	if a := d.frame(now.Add(40*time.Millisecond), 0, 0, 0, p); a.Up {
		t.Fatal("grace")
	}
	if a := d.tick(now.Add(161*time.Millisecond), p); !a.Up {
		t.Fatal("must release")
	}
}
func TestFourFingerCancels(t *testing.T) {
	p := defaults()
	d := dragState{}
	now := time.Now()
	d.frame(now, 3, 0, 0, p)
	d.frame(now, 3, 100, 0, p)
	if a := d.frame(now, 4, 0, 0, p); !a.Up {
		t.Fatal("four fingers must release")
	}
	if a := d.frame(now, 3, 100, 0, p); a.Down {
		t.Fatal("must reset anchor")
	}
}
func TestIdleRelease(t *testing.T) {
	p := defaults()
	d := dragState{}
	now := time.Now()
	d.frame(now, 3, 0, 0, p)
	d.frame(now, 3, 100, 0, p)
	if a := d.tick(now.Add(2*time.Second), p); !a.Up {
		t.Fatal("timeout release")
	}
}
func TestRelocationNoJump(t *testing.T) {
	p := defaults()
	d := dragState{}
	now := time.Now()
	d.frame(now, 3, 0, 0, p)
	d.frame(now, 3, 100, 0, p)
	d.frame(now, 0, 0, 0, p)
	if a := d.frame(now.Add(10*time.Millisecond), 3, 900, 900, p); a.Down || a.Up || a.DX != 0 || a.DY != 0 {
		t.Fatal("relocation jumped", a)
	}
}
