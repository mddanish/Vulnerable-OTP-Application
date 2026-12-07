package labs

import "strconv"

// labSummary returns a lab's summary by ID, for reuse in landing pages.
func labSummary(id string) string {
	if l, ok := Get(id); ok {
		return l.Summary
	}
	return ""
}

// pickGen returns the next generation token for a lab's rate counters, so a
// resend starts a fresh counter namespace.
func pickGen(env Env, pid int64, lab, lv string) string {
	v, _ := env.Get(pid, lab, lv, "gen")
	n, _ := strconv.Atoi(v)
	return strconv.Itoa(n + 1)
}
