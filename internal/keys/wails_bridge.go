//go:build !freebsd

package keys

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func init() {
	application.RegisterEvent[int](EventCountdown)
	application.RegisterEvent[string](EventSent)
}

func defaultEmitter(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}

// ServiceStartup initializes the platform Sender without failing application startup if backend access is unavailable.
func (s *KeyService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	return s.startup(ctx)
}
