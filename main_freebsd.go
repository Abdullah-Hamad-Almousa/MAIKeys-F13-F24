//go:build freebsd && cgo

package main

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>
#include <stdlib.h>

static GtkWidget *g_window = NULL;
static WebKitWebView *g_webview = NULL;

static void on_window_destroy(GtkWidget *widget, gpointer data) {
	(void)widget;
	(void)data;
	g_window = NULL;
	g_webview = NULL;
	gtk_main_quit();
}

static gboolean idle_eval_js(gpointer user_data) {
	char *js = (char *)user_data;
	if (g_webview != NULL && js != NULL) {
#if WEBKIT_CHECK_VERSION(2, 40, 0)
		webkit_web_view_evaluate_javascript(g_webview, js, -1, NULL, NULL, NULL, NULL, NULL);
#else
		webkit_web_view_run_javascript(g_webview, js, NULL, NULL, NULL);
#endif
	}
	g_free(js);
	return G_SOURCE_REMOVE;
}

static void ks_eval_js(const char *js) {
	if (js == NULL) {
		return;
	}
	g_idle_add(idle_eval_js, g_strdup(js));
}

static gboolean idle_set_always_on_top(gpointer user_data) {
	gboolean enabled = GPOINTER_TO_INT(user_data) != 0;
	if (g_window != NULL) {
		gtk_window_set_keep_above(GTK_WINDOW(g_window), enabled);
	}
	return G_SOURCE_REMOVE;
}

static void ks_set_always_on_top(int enabled) {
	g_idle_add(idle_set_always_on_top, GINT_TO_POINTER(enabled));
}

static gboolean idle_quit(gpointer user_data) {
	(void)user_data;
	gtk_main_quit();
	return G_SOURCE_REMOVE;
}

static void ks_quit(void) {
	g_idle_add(idle_quit, NULL);
}

static void ks_run_window(
	const char *url,
	const char *title,
	int width,
	int height,
	int min_w,
	int min_h,
	const unsigned char *icon_bytes,
	int icon_len
) {
	gtk_init(NULL, NULL);

	g_window = gtk_window_new(GTK_WINDOW_TOPLEVEL);
	gtk_window_set_title(GTK_WINDOW(g_window), title);
	gtk_window_set_default_size(GTK_WINDOW(g_window), width, height);
	gtk_widget_set_size_request(g_window, min_w, min_h);

	if (icon_bytes != NULL && icon_len > 0) {
		GdkPixbufLoader *loader = gdk_pixbuf_loader_new();
		if (loader != NULL) {
			if (gdk_pixbuf_loader_write(loader, icon_bytes, (gsize)icon_len, NULL) &&
				gdk_pixbuf_loader_close(loader, NULL)) {
				GdkPixbuf *pixbuf = gdk_pixbuf_loader_get_pixbuf(loader);
				if (pixbuf != NULL) {
					gtk_window_set_icon(GTK_WINDOW(g_window), pixbuf);
				}
			}
			g_object_unref(loader);
		}
	}

	g_webview = WEBKIT_WEB_VIEW(webkit_web_view_new());
	GdkRGBA bg = { 6.0 / 255.0, 7.0 / 255.0, 15.0 / 255.0, 1.0 };
	webkit_web_view_set_background_color(g_webview, &bg);

	WebKitSettings *settings = webkit_web_view_get_settings(g_webview);
	webkit_settings_set_enable_developer_extras(settings, FALSE);

	gtk_container_add(GTK_CONTAINER(g_window), GTK_WIDGET(g_webview));
	g_signal_connect(g_window, "destroy", G_CALLBACK(on_window_destroy), NULL);

	webkit_web_view_load_uri(g_webview, url);
	gtk_widget_show_all(g_window);
	gtk_main();
}
*/
import "C"

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"key-sender/internal/freebsdbridge"
	"key-sender/internal/keys"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIconPNG []byte

const preferredAddr = "127.0.0.1:47624"

func main() {
	runtime.LockOSThread()

	distFS, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		log.Fatalf("embed frontend/dist: %v", err)
	}

	ln, err := net.Listen("tcp", preferredAddr)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Fatalf("listen loopback: %v", err)
		}
	}
	origin := fmt.Sprintf("http://%s", ln.Addr().String())

	svc := keys.NewKeyService()
	svc.SetEmitter(func(name string, data any) {
		js, err := freebsdbridge.EventJS(name, data)
		if err != nil {
			log.Printf("encode event %s: %v", name, err)
			return
		}
		cJS := C.CString(js)
		C.ks_eval_js(cJS)
		C.free(unsafe.Pointer(cJS))
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := svc.Startup(ctx); err != nil {
		log.Printf("key service startup warning: %v", err)
	}

	hooks := freebsdbridge.Hooks{
		SetAlwaysOnTop: func(enabled bool) error {
			flag := 0
			if enabled {
				flag = 1
			}
			C.ks_set_always_on_top(C.int(flag))
			return nil
		},
		OpenURL: func(rawURL string) error {
			return exec.Command("xdg-open", rawURL).Start()
		},
	}

	srv := &http.Server{
		Handler: freebsdbridge.NewHandler(distFS, svc, origin, hooks),
	}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("http server error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		C.ks_quit()
	}()

	cURL := C.CString(origin + "/")
	defer C.free(unsafe.Pointer(cURL))
	cTitle := C.CString("Key Sender F13–F24")
	defer C.free(unsafe.Pointer(cTitle))

	var iconPtr *C.uchar
	var iconLen C.int
	if len(appIconPNG) > 0 {
		iconPtr = (*C.uchar)(unsafe.Pointer(&appIconPNG[0]))
		iconLen = C.int(len(appIconPNG))
	}

	C.ks_run_window(cURL, cTitle, 520, 560, 420, 480, iconPtr, iconLen)

	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
	if err := svc.ServiceShutdown(); err != nil {
		log.Printf("key service shutdown warning: %v", err)
	}
}
