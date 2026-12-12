package limits

import "testing"

func TestAllowsShortCall(t *testing.T) {
	d := Check(Policy{MaxCallSeconds: 300, CallsPerChildDay: 3, GlobalDailyMinutes: 120, MaxConcurrent: 2}, Usage{})
	if !d.Allow || d.MaxSeconds != 300 {
		t.Fatalf("%+v", d)
	}
}

func TestPerChild(t *testing.T) {
	d := Check(Policy{MaxCallSeconds: 300, CallsPerChildDay: 1, GlobalDailyMinutes: 120, MaxConcurrent: 2}, Usage{ChildCallsToday: 1})
	if d.Allow || d.Reason != "per_child" {
		t.Fatalf("%+v", d)
	}
}

func TestConcurrent(t *testing.T) {
	d := Check(Policy{MaxCallSeconds: 300, CallsPerChildDay: 3, GlobalDailyMinutes: 120, MaxConcurrent: 1}, Usage{ActiveCalls: 1})
	if d.Allow || d.Reason != "concurrent" {
		t.Fatalf("%+v", d)
	}
}

func TestDailyShortensAndBlocks(t *testing.T) {
	p := Policy{MaxCallSeconds: 300, CallsPerChildDay: 3, GlobalDailyMinutes: 5, MaxConcurrent: 2}
	d := Check(p, Usage{CompletedSeconds: 200})
	if !d.Allow || d.MaxSeconds != 100 {
		t.Fatalf("shorten %+v", d)
	}
	d = Check(p, Usage{CompletedSeconds: 290})
	if d.Allow || d.Reason != "daily" {
		t.Fatalf("block %+v", d)
	}
}

func TestSandboxCapsAtSixty(t *testing.T) {
	d := Check(Policy{MaxCallSeconds: 300, CallsPerChildDay: 3, GlobalDailyMinutes: 120, MaxConcurrent: 2, Sandbox: true}, Usage{})
	if !d.Allow || d.MaxSeconds != 60 {
		t.Fatalf("%+v", d)
	}
}
