package monitor

import "time"

// Snapshot holds the result of a single usage query.
type Snapshot struct {
	// A nil window means the usage period was not identified.
	FiveHourWindow *Window
	WeeklyWindow   *Window

	// BankedResets maps available reset IDs to expiration times.
	// A nil map means the list is incomplete.
	// A nil value means the reset does not expire.
	BankedResets map[string]*time.Time
}

// Window holds a reading for one usage period.
// A nil field means the reading is incomplete.
type Window struct {
	RemainingPercent *int
	ResetsAt         *time.Time
}
