package main

import "strconv"

func dword(n int) Value { return Value{Kind: "DWORD", Data: strconv.Itoa(n)} }
func flag(b bool) Value {
	if b {
		return dword(1)
	}
	return dword(0)
}
func winSpecs(p Profile) map[string]Value {
	dir := 0
	if !p.Natural {
		dir = 1
	}
	aap := 0
	if p.TypingGuard {
		aap = 2
	}
	return map[string]Value{"CursorSpeed": dword(1 + (p.Speed*19+50)/100), "ScrollDirection": dword(dir), "TapsEnabled": flag(p.Tap), "TwoFingerTapEnabled": flag(p.TwoFinger), "PanEnabled": flag(p.TwoFinger), "ZoomEnabled": flag(p.Pinch), "TapAndDrag": flag(p.TapDrag), "AAPThreshold": dword(aap)}
}

var winOrder = []string{"CursorSpeed", "ScrollDirection", "TapsEnabled", "TwoFingerTapEnabled", "PanEnabled", "ZoomEnabled", "TapAndDrag", "AAPThreshold"}
