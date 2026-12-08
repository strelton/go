// Package strelton provides error tracking and application monitoring.
package strelton

import (
	"sync"
	"time"
)

// Version is the package version.
const Version = "0.0.1"

// Event is a captured error.
type Event struct {
	Message string
	Context any
	Time    time.Time
}

var (
	mu        sync.Mutex
	enabled   bool
	maxEvents = 100
	buffer    []Event
)

// Init enables capture and sets the in-memory buffer cap.
func Init(n int) int {
	mu.Lock()
	defer mu.Unlock()

	enabled = true
	maxEvents = n
	return maxEvents
}

// CaptureError records an error and returns the event.
func CaptureError(message string, context any) Event {
	event := Event{Message: message, Context: context, Time: time.Now().UTC()}

	mu.Lock()
	defer mu.Unlock()

	if enabled {
		buffer = append(buffer, event)
		if len(buffer) > maxEvents {
			buffer = buffer[len(buffer)-maxEvents:]
		}
	}

	return event
}

// Events returns a copy of the captured buffer.
func Events() []Event {
	mu.Lock()
	defer mu.Unlock()

	out := make([]Event, len(buffer))
	copy(out, buffer)
	return out
}

// Reset clears the buffer and disables capture.
func Reset() {
	mu.Lock()
	defer mu.Unlock()

	buffer = nil
	enabled = false
}
