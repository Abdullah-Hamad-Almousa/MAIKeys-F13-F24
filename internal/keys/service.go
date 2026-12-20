package keys

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	// EventCountdown is emitted every second during the pre-send delay with remaining seconds (int).
	EventCountdown = "keysender:countdown"
	// EventSent is emitted after each key tap completes with the key name (string).
	EventSent = "keysender:sent"
)

func init() {
	application.RegisterEvent[int]("keysender:countdown")
	application.RegisterEvent[string]("keysender:sent")
}

// StatusInfo reports whether the platform key sender backend is ready.
type StatusInfo struct {
	Available       bool
	Backend         string
	Message         string
	UnsupportedKeys []string
}

type readyChecker interface {
	CheckReady() error
}

type keySupportReporter interface {
	UnsupportedKeys() []string
}

// SendRequest configures a key send sequence.
type SendRequest struct {
	Key        string
	DelayMs    int
	Repeat     int
	IntervalMs int
	HoldMs     int
}

type emitterFunc func(name string, data any)

// KeyService exposes key-sending operations and lifecycle hooks to Wails v3.
type KeyService struct {
	sendMu  sync.Mutex
	stateMu sync.Mutex

	baseCtx    context.Context
	sender     Sender
	initErr    error
	cancelSend context.CancelFunc
	emit       emitterFunc
}

// NewKeyService constructs a KeyService wired to the Wails application event bus.
func NewKeyService() *KeyService {
	return &KeyService{
		emit: defaultEmitter,
	}
}

func newKeyServiceWithSender(sender Sender, initErr error, emit emitterFunc) *KeyService {
	if emit == nil {
		emit = func(string, any) {}
	}
	return &KeyService{
		sender:  sender,
		initErr: initErr,
		emit:    emit,
	}
}

func defaultEmitter(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}

// ServiceStartup initializes the platform Sender without failing application startup if backend access is unavailable.
func (s *KeyService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	sender, err := newPlatformSender()

	s.stateMu.Lock()
	s.baseCtx = ctx
	s.sender = sender
	s.initErr = err
	s.stateMu.Unlock()

	return nil
}

// ServiceShutdown cancels any active send sequence and closes the platform Sender.
func (s *KeyService) ServiceShutdown() error {
	s.Cancel()

	s.sendMu.Lock()
	defer s.sendMu.Unlock()

	s.stateMu.Lock()
	sender := s.sender
	s.sender = nil
	s.stateMu.Unlock()

	if sender != nil {
		return sender.Close()
	}
	return nil
}

// Keys returns all supported extended function key names (F13–F24).
func (s *KeyService) Keys() []string {
	out := make([]string, len(All))
	copy(out, All)
	return out
}

// Status reports the current backend availability and diagnostic message.
func (s *KeyService) Status() StatusInfo {
	s.stateMu.Lock()
	sender := s.sender
	initErr := s.initErr
	s.stateMu.Unlock()

	if sender == nil {
		msg := "backend unavailable"
		if initErr != nil {
			msg = initErr.Error()
		}
		return StatusInfo{
			Available: false,
			Backend:   backendName,
			Message:   msg,
		}
	}

	var unsupported []string
	if reporter, ok := sender.(keySupportReporter); ok {
		unsupported = reporter.UnsupportedKeys()
	}

	if checker, ok := sender.(readyChecker); ok {
		if err := checker.CheckReady(); err != nil {
			return StatusInfo{
				Available:       false,
				Backend:         backendName,
				Message:         err.Error(),
				UnsupportedKeys: unsupported,
			}
		}
	}

	return StatusInfo{
		Available:       true,
		Backend:         backendName,
		Message:         "ready",
		UnsupportedKeys: unsupported,
	}
}

// Cancel stops any pending countdown or active repeat sequence.
func (s *KeyService) Cancel() {
	s.stateMu.Lock()
	cancel := s.cancelSend
	s.stateMu.Unlock()

	if cancel != nil {
		cancel()
	}
}

// Send validates and clamps req, runs the optional countdown, and emits key taps.
func (s *KeyService) Send(req SendRequest) error {
	if !Valid(req.Key) {
		return fmt.Errorf("invalid key %q: must be F13–F24", req.Key)
	}
	req = clampSendRequest(req)

	s.sendMu.Lock()
	defer s.sendMu.Unlock()

	s.stateMu.Lock()
	sender := s.sender
	initErr := s.initErr
	baseCtx := s.baseCtx
	s.stateMu.Unlock()

	if sender == nil {
		if initErr != nil {
			return initErr
		}
		return errors.New("key sender backend is not initialized")
	}

	if baseCtx == nil {
		baseCtx = context.Background()
	}
	ctx, cancel := context.WithCancel(baseCtx)
	s.stateMu.Lock()
	s.cancelSend = cancel
	s.stateMu.Unlock()

	defer func() {
		cancel()
		s.stateMu.Lock()
		s.cancelSend = nil
		s.stateMu.Unlock()
	}()

	if err := s.runCountdown(ctx, req.DelayMs); err != nil {
		return err
	}

	hold := time.Duration(req.HoldMs) * time.Millisecond
	interval := time.Duration(req.IntervalMs) * time.Millisecond

	for i := 0; i < req.Repeat; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := sender.Tap(req.Key, hold); err != nil {
			return err
		}
		s.emit(EventSent, req.Key)

		if i < req.Repeat-1 {
			if err := sleepContext(ctx, interval); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *KeyService) runCountdown(ctx context.Context, delayMs int) error {
	if delayMs <= 0 {
		return nil
	}

	remainingMs := delayMs
	for remainingMs > 0 {
		remainingSec := (remainingMs + 999) / 1000
		s.emit(EventCountdown, remainingSec)

		stepMs := min(remainingMs, 1000)
		if err := sleepContext(ctx, time.Duration(stepMs)*time.Millisecond); err != nil {
			return err
		}
		remainingMs -= stepMs
	}

	s.emit(EventCountdown, 0)
	return nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func clampSendRequest(req SendRequest) SendRequest {
	req.DelayMs = clampInt(req.DelayMs, 0, 10000)
	req.Repeat = clampInt(req.Repeat, 1, 100)
	req.IntervalMs = clampInt(req.IntervalMs, 20, 5000)
	req.HoldMs = clampInt(req.HoldMs, 10, 1000)
	return req
}

func clampInt(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
