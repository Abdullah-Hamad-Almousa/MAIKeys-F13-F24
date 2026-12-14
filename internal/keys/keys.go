package keys

import "time"

// Key describes a supported function key and its display/ordering index.
type Key struct {
	Name  string
	Index int
}

// All lists all supported extended function keys in order.
var All = []string{
	"F13", "F14", "F15", "F16",
	"F17", "F18", "F19", "F20",
	"F21", "F22", "F23", "F24",
}

var validKeys = func() map[string]struct{} {
	m := make(map[string]struct{}, len(All))
	for _, k := range All {
		m[k] = struct{}{}
	}
	return m
}()

// Valid reports whether name is one of the supported keys (F13–F24).
func Valid(name string) bool {
	_, ok := validKeys[name]
	return ok
}

// Sender emits key tap events to the operating system and releases resources on Close.
type Sender interface {
	Tap(name string, hold time.Duration) error
	Close() error
}
