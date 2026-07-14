package clock

import "time"

// Source provides the current time to application services.
type Source interface {
	Now() time.Time
}

// SourceFunc adapts a function for use as a Source.
type SourceFunc func() time.Time

func (f SourceFunc) Now() time.Time { return f() }

// Now returns the current system time.
func Now() time.Time { return time.Now() }
