//go:build freebsd

package keys

import "context"

func defaultEmitter(string, any) {}

// SetEmitter replaces the event emitter callback used for countdown and sent events.
// Passing nil installs a no-op emitter.
func (s *KeyService) SetEmitter(fn func(name string, data any)) {
	if fn == nil {
		fn = func(string, any) {}
	}
	s.stateMu.Lock()
	s.emit = fn
	s.stateMu.Unlock()
}

// Startup initializes the platform Sender without failing application startup if backend access is unavailable.
func (s *KeyService) Startup(ctx context.Context) error {
	return s.startup(ctx)
}
