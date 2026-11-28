package main

type valueCap struct {
	page, link, usage uint16
	report            byte
	min, max          int32
}

// A conservative preflight, not proof of live compatibility. Require the
// Contact Count and at least three complete contact collections in one report.
// Hybrid packet assembly remains disabled until independently validated.
func parallelDescriptorCandidate(caps []valueCap) bool {
	counts := map[byte]bool{}
	slots := map[byte]map[uint16]uint8{}
	for _, c := range caps {
		if c.link == 0 {
			if c.page == 0xd && c.usage == 0x54 {
				counts[c.report] = true
			}
			continue
		}
		var bit uint8
		switch {
		case c.page == 0xd && c.usage == 0x51:
			bit = 1
		case c.page == 1 && c.usage == 0x30 && c.max > c.min:
			bit = 2
		case c.page == 1 && c.usage == 0x31 && c.max > c.min:
			bit = 4
		default:
			continue
		}
		if slots[c.report] == nil {
			slots[c.report] = map[uint16]uint8{}
		}
		slots[c.report][c.link] |= bit
	}
	for report, group := range slots {
		if !counts[report] {
			continue
		}
		n := 0
		for _, mask := range group {
			if mask == 7 {
				n++
			}
		}
		if n >= 3 {
			return true
		}
	}
	return false
}
