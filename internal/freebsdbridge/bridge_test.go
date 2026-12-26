package freebsdbridge

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"key-sender/internal/keys"
)

func TestMethodIDsMatchGeneratedBindings(t *testing.T) {
	cases := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"AppInfo", idAppInfo, 1161177624},
		{"Cancel", idCancel, 707248483},
		{"GetAutostart", idGetAutostart, 1052675472},
		{"Keys", idKeys, 3556539381},
		{"Releases", idReleases, 2288950255},
		{"Send", idSend, 3608653447},
		{"SetAutostart", idSetAutostart, 3918348444},
		{"Status", idStatus, 1352106583},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s methodID = %d, want %d", tc.name, tc.got, tc.want)
		}
	}
}

func postRuntime(t *testing.T, h http.Handler, origin string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHandlerRuntimeEndpointsAndStaticAssets(t *testing.T) {
	const allowedOrigin = "http://127.0.0.1:47624"
	distFS := fstest.MapFS{
		"index.html": {Data: []byte("<!doctype html><title>Key Sender</title>")},
	}

	svc := keys.NewKeyService()
	var gotAlwaysOnTop []bool
	var gotURLs []string
	h := NewHandler(distFS, svc, allowedOrigin, Hooks{
		SetAlwaysOnTop: func(enabled bool) error {
			gotAlwaysOnTop = append(gotAlwaysOnTop, enabled)
			return nil
		},
		OpenURL: func(rawURL string) error {
			gotURLs = append(gotURLs, rawURL)
			return nil
		},
	})

	// Static asset serving.
	getReq := httptest.NewRequest(http.MethodGet, "/", nil)
	getRec := httptest.NewRecorder()
	h.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK || !strings.Contains(getRec.Body.String(), "Key Sender") {
		t.Fatalf("GET / = (%d, %q), want 200 with Key Sender", getRec.Code, getRec.Body.String())
	}

	// Mismatched origin rejected.
	forbRec := postRuntime(t, h, "https://evil.example", map[string]any{
		"object": objCall,
		"method": methodCallBinding,
		"args":   map[string]any{"methodID": idKeys},
	})
	if forbRec.Code != http.StatusForbidden {
		t.Fatalf("mismatched Origin status = %d, want 403", forbRec.Code)
	}

	// GetAutostart
	autostartRec := postRuntime(t, h, allowedOrigin, map[string]any{
		"object": objCall,
		"method": methodCallBinding,
		"args":   map[string]any{"methodID": idGetAutostart},
	})
	if autostartRec.Code != http.StatusOK {
		t.Fatalf("GetAutostart status = %d, body = %s", autostartRec.Code, autostartRec.Body.String())
	}
	var autoStatus keys.AutostartStatus
	if err := json.Unmarshal(autostartRec.Body.Bytes(), &autoStatus); err != nil {
		t.Fatalf("decode GetAutostart: %v", err)
	}

	// Keys
	keysRec := postRuntime(t, h, allowedOrigin, map[string]any{
		"object": objCall,
		"method": methodCallBinding,
		"args":   map[string]any{"methodID": idKeys},
	})
	if keysRec.Code != http.StatusOK {
		t.Fatalf("Keys status = %d, body = %s", keysRec.Code, keysRec.Body.String())
	}
	var gotKeys []string
	if err := json.Unmarshal(keysRec.Body.Bytes(), &gotKeys); err != nil {
		t.Fatalf("decode Keys: %v", err)
	}
	if !reflect.DeepEqual(gotKeys, keys.All) {
		t.Fatalf("Keys = %v, want %v", gotKeys, keys.All)
	}

	// Status
	statusRec := postRuntime(t, h, allowedOrigin, map[string]any{
		"object": objCall,
		"method": methodCallBinding,
		"args":   map[string]any{"methodID": idStatus},
	})
	if statusRec.Code != http.StatusOK {
		t.Fatalf("Status code = %d, body = %s", statusRec.Code, statusRec.Body.String())
	}
	var st keys.StatusInfo
	if err := json.Unmarshal(statusRec.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode Status: %v", err)
	}
	if st.Available {
		t.Fatalf("Status.Available = true before Startup, want false")
	}

	// AppInfo
	infoRec := postRuntime(t, h, allowedOrigin, map[string]any{
		"object": objCall,
		"method": methodCallBinding,
		"args":   map[string]any{"methodID": idAppInfo},
	})
	if infoRec.Code != http.StatusOK {
		t.Fatalf("AppInfo code = %d, body = %s", infoRec.Code, infoRec.Body.String())
	}
	var info keys.VersionInfo
	if err := json.Unmarshal(infoRec.Body.Bytes(), &info); err != nil {
		t.Fatalf("decode AppInfo: %v", err)
	}
	if info.Current == "" || info.RepoURL == "" {
		t.Fatalf("unexpected AppInfo: %+v", info)
	}

	// Send with invalid key returns HTTP 422 RuntimeError.
	sendRec := postRuntime(t, h, allowedOrigin, map[string]any{
		"object": objCall,
		"method": methodCallBinding,
		"args": map[string]any{
			"methodID": idSend,
			"args": []any{
				map[string]any{"Key": "F99", "DelayMs": 0, "Repeat": 1, "IntervalMs": 20, "HoldMs": 10},
			},
		},
	})
	if sendRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("Send(F99) status = %d, want 422 (body=%s)", sendRec.Code, sendRec.Body.String())
	}
	var errResp errorResponse
	if err := json.Unmarshal(sendRec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("decode errorResponse: %v", err)
	}
	if errResp.Kind != "RuntimeError" || !strings.Contains(errResp.Message, "invalid key") {
		t.Fatalf("unexpected errorResponse: %+v", errResp)
	}

	// Unknown method returns HTTP 400 ReferenceError.
	unkRec := postRuntime(t, h, allowedOrigin, map[string]any{
		"object": objCall,
		"method": methodCallBinding,
		"args":   map[string]any{"methodID": 999999},
	})
	if unkRec.Code != http.StatusBadRequest {
		t.Fatalf("unknown method status = %d, want 400", unkRec.Code)
	}
	if err := json.Unmarshal(unkRec.Body.Bytes(), &errResp); err != nil || errResp.Kind != "ReferenceError" {
		t.Fatalf("unexpected unknown method error: %+v (err=%v)", errResp, err)
	}

	// Cancel
	cancelRec := postRuntime(t, h, allowedOrigin, map[string]any{
		"object": objCall,
		"method": methodCallBinding,
		"args":   map[string]any{"methodID": idCancel},
	})
	if cancelRec.Code != http.StatusOK {
		t.Fatalf("Cancel status = %d, want 200", cancelRec.Code)
	}

	// Window.SetAlwaysOnTop
	winRec := postRuntime(t, h, allowedOrigin, map[string]any{
		"object": objWindow,
		"method": methodSetAlwaysOnTop,
		"args":   map[string]any{"alwaysOnTop": true},
	})
	if winRec.Code != http.StatusOK || !reflect.DeepEqual(gotAlwaysOnTop, []bool{true}) {
		t.Fatalf("SetAlwaysOnTop = (%d, %v), want (200, [true])", winRec.Code, gotAlwaysOnTop)
	}

	// Unknown Window method succeeds as no-op.
	noopRec := postRuntime(t, h, allowedOrigin, map[string]any{
		"object": objWindow,
		"method": 99,
	})
	if noopRec.Code != http.StatusOK {
		t.Fatalf("unknown Window method status = %d, want 200", noopRec.Code)
	}

	// Browser.OpenURL valid https succeeds.
	okURLRec := postRuntime(t, h, allowedOrigin, map[string]any{
		"object": objBrowser,
		"method": methodBrowserOpenURL,
		"args":   map[string]any{"url": "https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases"},
	})
	if okURLRec.Code != http.StatusOK || len(gotURLs) != 1 {
		t.Fatalf("OpenURL(https) = (%d, %v), body=%s", okURLRec.Code, gotURLs, okURLRec.Body.String())
	}

	// Browser.OpenURL rejects dangerous schemes.
	for _, bad := range []string{"javascript:alert(1)", "file:///etc/passwd", "ftp://example.com"} {
		badRec := postRuntime(t, h, allowedOrigin, map[string]any{
			"object": objBrowser,
			"method": methodBrowserOpenURL,
			"args":   map[string]any{"url": bad},
		})
		if badRec.Code != http.StatusBadRequest {
			body, _ := io.ReadAll(badRec.Body)
			t.Errorf("OpenURL(%q) status = %d, want 400 (body=%s)", bad, badRec.Code, string(body))
		}
	}
	if len(gotURLs) != 1 {
		t.Fatalf("OpenURL hook called for invalid URLs: %v", gotURLs)
	}
}

func TestEventJS(t *testing.T) {
	cdJS, err := EventJS(keys.EventCountdown, 3)
	if err != nil {
		t.Fatalf("EventJS countdown error: %v", err)
	}
	wantCD := `window._wails && window._wails.dispatchWailsEvent && window._wails.dispatchWailsEvent({"name":"keysender:countdown","data":3});`
	if cdJS != wantCD {
		t.Errorf("countdown JS = %s, want %s", cdJS, wantCD)
	}

	sentJS, err := EventJS(keys.EventSent, "F13")
	if err != nil {
		t.Fatalf("EventJS sent error: %v", err)
	}
	wantSent := `window._wails && window._wails.dispatchWailsEvent && window._wails.dispatchWailsEvent({"name":"keysender:sent","data":"F13"});`
	if sentJS != wantSent {
		t.Errorf("sent JS = %s, want %s", sentJS, wantSent)
	}
}
