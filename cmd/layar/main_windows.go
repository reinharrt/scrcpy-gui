package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	webview "github.com/jchv/go-webview2"
	"github.com/reinharrt/scrcpy-gui/internal/app"
	"github.com/reinharrt/scrcpy-gui/licenses"
	"github.com/reinharrt/scrcpy-gui/ui"
)

func alert(message string) {
	text, _ := syscall.UTF16PtrFromString(message)
	title, _ := syscall.UTF16PtrFromString("scrcpy GUI")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	configDir, err := os.UserConfigDir()
	if err != nil {
		alert(err.Error())
		return
	}
	// Retain the original directory so upgrades keep settings and WebView2 data.
	configDir = filepath.Join(configDir, "Layar")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		alert(err.Error())
		return
	}
	if err := licenses.Write(filepath.Join(configDir, "licenses")); err != nil {
		alert("Could not save component licenses: " + err.Error())
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	controller := app.New(filepath.Join(configDir, "settings.json"))
	view := webview.NewWithOptions(webview.WebViewOptions{DataPath: filepath.Join(configDir, "WebView2"), AutoFocus: true, WindowOptions: webview.WindowOptions{Title: "scrcpy GUI", Width: 760, Height: 720, Center: true, IconId: 1}})
	if view == nil {
		cancel()
		alert("WebView2 Runtime is unavailable. Install Microsoft Edge WebView2 Evergreen Runtime, then reopen scrcpy GUI.")
		return
	}
	defer view.Destroy()
	view.SetSize(560, 500, webview.HintMin)
	token := rand.Text()
	var workers sync.WaitGroup
	reply := func(id int, value any, err error) {
		if ctx.Err() != nil {
			return
		}
		response := struct {
			Value any    `json:"value"`
			Error string `json:"error"`
		}{Value: value}
		if err != nil {
			response.Error = err.Error()
		}
		encoded, marshalErr := json.Marshal(response)
		if marshalErr != nil {
			return
		}
		view.Dispatch(func() {
			if ctx.Err() == nil {
				view.Eval("window.layarReply(" + strconv.Itoa(id) + "," + string(encoded) + ")")
			}
		})
	}
	err = view.Bind("nativeRequest", func(secret string, id int, method string, payload json.RawMessage) error {
		if secret != token {
			return errors.New("Invalid bridge token")
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if method == "open-author" {
			reply(id, nil, openAuthor(uintptr(view.Window())))
			return nil
		}
		if method == "browse" {
			path, err := pickScrcpy(uintptr(view.Window()))
			reply(id, path, err)
			return nil
		}
		workers.Add(1)
		go func() {
			defer workers.Done()
			value, err := controller.Handle(ctx, method, payload)
			reply(id, value, err)
		}()
		return nil
	})
	if err != nil {
		cancel()
		alert(err.Error())
		return
	}
	view.SetHtml(strings.ReplaceAll(ui.HTML(), "__NATIVE_TOKEN__", token))
	view.Run()
	cancel()
	workers.Wait()
	if err := controller.Stop(); err != nil {
		alert("Could not close scrcpy: " + err.Error())
	}
}
