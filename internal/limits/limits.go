// Package limits decides whether a new Santa call is allowed.
package limits

// Policy is the configured ceiling. Zero daily minutes or zero calls per child blocks new calls.
type Policy struct {
	MaxCallSeconds     int
	CallsPerChildDay   int
	GlobalDailyMinutes int
	MaxConcurrent      int
	Sandbox            bool
}

// Usage is what has already been spent today, in Europe/Tallinn.
type Usage struct {
	ChildCallsToday  int
	CompletedSeconds int
	ReservedSeconds  int
	ActiveCalls      int
}

// Decision is the result of a check.
type Decision struct {
	Allow      bool
	MaxSeconds int
	Reason     string
}

// Check reserves a new call against the daily minute cap and the concurrency cap.
func Check(p Policy, u Usage) Decision {
	if p.CallsPerChildDay >= 0 && u.ChildCallsToday >= p.CallsPerChildDay {
		return Decision{Reason: "per_child"}
	}
	if u.ActiveCalls >= p.MaxConcurrent {
		return Decision{Reason: "concurrent"}
	}
	capSeconds := p.GlobalDailyMinutes * 60
	used := u.CompletedSeconds + u.ReservedSeconds
	remain := capSeconds - used
	if remain < 30 {
		return Decision{Reason: "daily"}
	}
	max := p.MaxCallSeconds
	if max > remain {
		max = remain
	}
	if p.Sandbox && max > 60 {
		max = 60
	}
	if max < 30 {
		return Decision{Reason: "daily"}
	}
	return Decision{Allow: true, MaxSeconds: max}
}
