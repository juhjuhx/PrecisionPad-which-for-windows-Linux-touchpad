package main

import "testing"

func descriptorFixture(slots int, report byte) []valueCap {
	caps := []valueCap{{page: 0xd, usage: 0x54, report: report}}
	for i := 1; i <= slots; i++ {
		l := uint16(i)
		caps = append(caps, valueCap{page: 0xd, link: l, usage: 0x51, report: report}, valueCap{page: 1, link: l, usage: 0x30, report: report, min: 0, max: 1000}, valueCap{page: 1, link: l, usage: 0x31, report: report, min: 0, max: 1000})
	}
	return caps
}
func TestParallelDescriptorGate(t *testing.T) {
	for _, n := range []int{1, 2} {
		if parallelDescriptorCandidate(descriptorFixture(n, 1)) {
			t.Fatalf("%d-slot descriptor cannot carry complete 3-contact packet", n)
		}
	}
	if !parallelDescriptorCandidate(descriptorFixture(3, 1)) || !parallelDescriptorCandidate(descriptorFixture(5, 0)) {
		t.Fatal("parallel candidate rejected")
	}
	caps := descriptorFixture(3, 1)
	caps[len(caps)-1].report = 2
	if parallelDescriptorCandidate(caps) {
		t.Fatal("mixed report IDs accepted")
	}
	caps = descriptorFixture(3, 1)
	caps[len(caps)-1].max = 0
	if parallelDescriptorCandidate(caps) {
		t.Fatal("invalid coordinate range accepted")
	}
	if parallelDescriptorCandidate(descriptorFixture(3, 1)[1:]) {
		t.Fatal("missing count accepted")
	}
	caps = descriptorFixture(2, 1)
	caps = append(caps, caps[1:]...)
	if parallelDescriptorCandidate(caps) {
		t.Fatal("duplicate slots counted twice")
	}
}
