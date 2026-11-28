package main

import "errors"

// Shared seam for the Windows synthetic button latch. Keep ownership if sending
// a release fails. The caller owns serialization and all actual OS operations.
func releaseOwnedButton(held *bool, sendUp func() bool) error {
	if !*held {
		return nil
	}
	if !sendUp() {
		return errors.New("synthetic button release failed; retry Stop; do not assume button is released")
	}
	*held = false
	return nil
}
