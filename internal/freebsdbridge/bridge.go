package freebsdbridge

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io/fs"
	"net/http"
	"net/url"
	"strings"

	"key-sender/internal/keys"
)

const (
	serviceFQNPrefix = "key-sender/internal/keys.KeyService."

	objCall       = 0
	objWindow     = 6
	objBrowser    = 9
	objCancelCall = 10

	methodCallBinding    = 0
	methodSetAlwaysOnTop = 25
	methodBrowserOpenURL = 0
)

var (
	idAppInfo      = methodID("AppInfo")
	idCancel       = methodID("Cancel")
	idGetAutostart = methodID("GetAutostart")
	idKeys         = methodID("Keys")
	idReleases     = methodID("Releases")
	idSend         = methodID("Send")
	idSetAutostart = methodID("SetAutostart")
	idStatus       = methodID("Status")
)

func methodID(name string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(serviceFQNPrefix + name))
	return h.Sum32()
}

// Hooks connects window and browser runtime calls to the native desktop shell.
type Hooks struct {
	SetAlwaysOnTop func(enabled bool) error
	OpenURL        func(rawURL string) error
}

type runtimeRequest struct {
	Object int             `json:"object"`
	Method int             `json:"method"`
	Args   json.RawMessage `json:"args"`
}

type callArgs struct {
	MethodID   uint32            `json:"methodID"`
	MethodName string            `json:"methodName"`
	Args       []json.RawMessage `json:"args"`
}

type errorResponse struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

type eventPayload struct {
	Name string `json:"name"`
	Data any    `json:"data"`
}

// NewHandler serves the embedded frontend distFS and handles Wails-compatible
// runtime RPC requests on POST /wails/runtime.
func NewHandler(distFS fs.FS, svc *keys.KeyService, allowedOrigin string, hooks Hooks) http.Handler {
	fileServer := http.FileServer(http.FS(distFS))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wails/runtime" {
			handleRuntime(w, r, svc, allowedOrigin, hooks)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}

func handleRuntime(w http.ResponseWriter, r *http.Request, svc *keys.KeyService, allowedOrigin string, hooks Hooks) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if allowedOrigin != "" {
		if origin := r.Header.Get("Origin"); origin != "" && origin != allowedOrigin {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return
		}
	}

	var req runtimeRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "TypeError", fmt.Sprintf("invalid runtime request: %v", err))
		return
	}

	switch req.Object {
	case objCall:
		if req.Method != methodCallBinding {
			writeJSON(w, http.StatusOK, nil)
			return
		}
		handleServiceCall(w, req.Args, svc)

	case objCancelCall:
		writeJSON(w, http.StatusOK, nil)

	case objWindow:
		if req.Method == methodSetAlwaysOnTop {
			var payload struct {
				AlwaysOnTop bool `json:"alwaysOnTop"`
			}
			if err := json.Unmarshal(req.Args, &payload); err != nil {
				writeError(w, http.StatusBadRequest, "TypeError", fmt.Sprintf("invalid alwaysOnTop args: %v", err))
				return
			}
			if hooks.SetAlwaysOnTop != nil {
				if err := hooks.SetAlwaysOnTop(payload.AlwaysOnTop); err != nil {
					writeError(w, http.StatusUnprocessableEntity, "RuntimeError", err.Error())
					return
				}
			}
		}
		// Other Window methods (e.g., drag/telemetry) succeed as no-ops.
		writeJSON(w, http.StatusOK, nil)

	case objBrowser:
		if req.Method == methodBrowserOpenURL {
			var payload struct {
				URL string `json:"url"`
			}
			if err := json.Unmarshal(req.Args, &payload); err != nil {
				writeError(w, http.StatusBadRequest, "TypeError", fmt.Sprintf("invalid OpenURL args: %v", err))
				return
			}
			parsed, err := url.Parse(strings.TrimSpace(payload.URL))
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
				writeError(w, http.StatusBadRequest, "TypeError", "only http and https URLs are allowed")
				return
			}
			if hooks.OpenURL != nil {
				if err := hooks.OpenURL(parsed.String()); err != nil {
					writeError(w, http.StatusUnprocessableEntity, "RuntimeError", err.Error())
					return
				}
			}
		}
		writeJSON(w, http.StatusOK, nil)

	default:
		// Ignore non-critical runtime objects (e.g., ContextMenu, Events).
		writeJSON(w, http.StatusOK, nil)
	}
}

func handleServiceCall(w http.ResponseWriter, rawArgs json.RawMessage, svc *keys.KeyService) {
	var args callArgs
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		writeError(w, http.StatusBadRequest, "TypeError", fmt.Sprintf("invalid call args: %v", err))
		return
	}

	targetID := args.MethodID
	if targetID == 0 && args.MethodName != "" {
		name := args.MethodName
		if strings.HasPrefix(name, serviceFQNPrefix) {
			name = strings.TrimPrefix(name, serviceFQNPrefix)
		}
		targetID = methodID(name)
	}

	switch targetID {
	case idAppInfo:
		writeJSON(w, http.StatusOK, svc.AppInfo())

	case idCancel:
		svc.Cancel()
		writeJSON(w, http.StatusOK, nil)

	case idGetAutostart:
		writeJSON(w, http.StatusOK, svc.GetAutostart())

	case idKeys:
		writeJSON(w, http.StatusOK, svc.Keys())

	case idReleases:
		releases, err := svc.Releases()
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "RuntimeError", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, releases)

	case idSend:
		if len(args.Args) < 1 {
			writeError(w, http.StatusBadRequest, "TypeError", "missing SendRequest argument")
			return
		}
		var req keys.SendRequest
		if err := json.Unmarshal(args.Args[0], &req); err != nil {
			writeError(w, http.StatusBadRequest, "TypeError", fmt.Sprintf("invalid SendRequest: %v", err))
			return
		}
		if err := svc.Send(req); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "RuntimeError", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, nil)

	case idSetAutostart:
		if len(args.Args) < 1 {
			writeError(w, http.StatusBadRequest, "TypeError", "missing enabled argument")
			return
		}
		var enabled bool
		if err := json.Unmarshal(args.Args[0], &enabled); err != nil {
			writeError(w, http.StatusBadRequest, "TypeError", fmt.Sprintf("invalid enabled argument: %v", err))
			return
		}
		st, err := svc.SetAutostart(enabled)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "RuntimeError", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, st)

	case idStatus:
		writeJSON(w, http.StatusOK, svc.Status())

	default:
		writeError(w, http.StatusBadRequest, "ReferenceError", fmt.Sprintf("unknown bound method id %d (%q)", args.MethodID, args.MethodName))
	}
}

// EventJS returns a JavaScript snippet that dispatches an event through @wailsio/runtime.
func EventJS(name string, data any) (string, error) {
	b, err := json.Marshal(eventPayload{Name: name, Data: data})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("window._wails && window._wails.dispatchWailsEvent && window._wails.dispatchWailsEvent(%s);", string(b)), nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, kind, message string) {
	writeJSON(w, status, errorResponse{Kind: kind, Message: message})
}
