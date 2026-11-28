package main

import (
	"errors"
	"fmt"
	"math"
	"time"
)

type Profile struct {
	Speed        int     `json:"speed"`
	Natural      bool    `json:"natural"`
	Tap          bool    `json:"tap"`
	TwoFinger    bool    `json:"twoFinger"`
	Pinch        bool    `json:"pinch"`
	TypingGuard  bool    `json:"typingGuard"`
	TapDrag      bool    `json:"tapDrag"`
	ScrollFactor float64 `json:"scrollFactor"`
	Adaptive     bool    `json:"adaptive"`
	Drag         bool    `json:"drag"`
	Gain         float64 `json:"gain"`
	Threshold    float64 `json:"threshold"`
	Grace        int     `json:"grace"`
}

func defaults() Profile {
	return Profile{50, true, true, true, true, true, false, 1, true, false, 1.8, 4, 160}
}
func (p Profile) validate() error {
	if p.Speed < 0 || p.Speed > 100 || p.Grace < 0 || p.Grace > 400 || !inRange(p.ScrollFactor, .2, 3) || !inRange(p.Gain, .3, 5) || !inRange(p.Threshold, 1, 30) {
		return errors.New("profile values out of range")
	}
	return nil
}
func inRange(v, lo, hi float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= lo && v <= hi
}

type action struct {
	Down, Up bool
	DX, DY   float64
}
type dragState struct {
	active, anchored bool
	x, y, ax, ay     float64
	last, lifted     time.Time
}

func (d *dragState) cancel() action { a := action{Up: d.active}; *d = dragState{}; return a }
func (d *dragState) tick(now time.Time, p Profile) action {
	if !d.last.IsZero() && now.Sub(d.last) > 500*time.Millisecond {
		return d.cancel()
	}
	if !d.lifted.IsZero() && now.Sub(d.lifted) >= time.Duration(p.Grace)*time.Millisecond {
		return d.cancel()
	}
	return action{}
}
func (d *dragState) frame(now time.Time, n int, x, y float64, p Profile) action {
	if n >= 4 || n < 0 || !inRange(x, -10000, 10000) || !inRange(y, -10000, 10000) {
		return d.cancel()
	}
	// A stale gesture must release before accepting any new anchor.
	if a := d.tick(now, p); a.Up {
		return a
	}
	d.last = now
	if n != 3 {
		if !d.active {
			return d.cancel()
		}
		// Keep a short lift grace, but release if only one/two contacts remain for an extended interval.
		if d.lifted.IsZero() {
			d.lifted = now
		}
		d.anchored = false
		if p.Grace == 0 {
			return d.cancel()
		}
		return action{}
	}
	if !d.anchored {
		d.x = x
		d.y = y
		d.ax = x
		d.ay = y
		d.anchored = true
		d.lifted = time.Time{}
		return action{}
	}
	d.lifted = time.Time{}
	if !d.active {
		if math.Hypot(x-d.ax, y-d.ay) < p.Threshold {
			return action{}
		}
		d.active = true
		d.x = x
		d.y = y
		return action{Down: true}
	}
	dx, dy := x-d.x, y-d.y
	d.x = x
	d.y = y
	// Fail closed on improbable centroid jump (contact replacement or corrupt report).
	if math.Hypot(dx, dy) > 180 {
		return d.cancel()
	}
	return action{DX: dx * p.Gain, DY: dy * p.Gain}
}

type Device struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Fingerprint string `json:"fingerprint"`
	Gesture     bool   `json:"gesture"`
}
type Value struct {
	Kind    string `json:"kind"`
	Data    string `json:"data"`
	Missing bool   `json:"missing,omitempty"`
}
type Change struct {
	Key    string `json:"key"`
	Before Value  `json:"before"`
	After  Value  `json:"after"`
}
type Snapshot struct {
	Version  int      `json:"version"`
	Platform string   `json:"platform"`
	Device   Device   `json:"device"`
	Changes  []Change `json:"changes"`
}
type Backend interface {
	devices() ([]Device, error)
	plan(Device, Profile) ([]Change, []string, error)
	read(Device, string) (Value, error)
	write(Device, string, Value) error
	settings() error
	startDrag(Profile) error
	stopDrag() error
	dragStatus() string
}

func equal(a, b Value) bool {
	if a.Missing || b.Missing {
		return a.Missing == b.Missing
	}
	if a.Kind != b.Kind {
		return false
	}
	if a.Kind == "d" {
		var x, y float64
		if _, e := fmt.Sscan(a.Data, &x); e != nil {
			return false
		}
		if _, e := fmt.Sscan(b.Data, &y); e != nil {
			return false
		}
		return math.Abs(x-y) < .00001
	}
	return a.Data == b.Data
}
