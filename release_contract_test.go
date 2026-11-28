package main

import "testing"

func TestReleaseFailureRetainsOwnership(t *testing.T) {
	held := true
	calls := 0
	err := releaseOwnedButton(&held, func() bool { calls++; return false })
	if err == nil || !held || calls != 1 {
		t.Fatalf("failed release must be visible and retain ownership: err=%v held=%v calls=%d", err, held, calls)
	}
	if err := releaseOwnedButton(&held, func() bool { calls++; return true }); err != nil || held || calls != 2 {
		t.Fatalf("retry must clear latch only on success: %v %v %d", err, held, calls)
	}
	if err := releaseOwnedButton(&held, func() bool { calls++; return false }); err != nil || calls != 2 {
		t.Fatal("no synthetic ownership: must not release")
	}
}
