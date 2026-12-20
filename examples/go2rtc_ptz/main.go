// go2rtc_ptz is a double-click build of go2rtc for watching and moving Xiaomi cameras.
//
// It reads go2rtc.yaml from the folder of the executable (not from the working
// directory, which is the home folder when started from Finder) and opens
// the PTZ page in the default browser once the API is up.
package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"time"

	"github.com/AlexxIT/go2rtc/internal/api"
	"github.com/AlexxIT/go2rtc/internal/api/ws"
	"github.com/AlexxIT/go2rtc/internal/app"
	"github.com/AlexxIT/go2rtc/internal/debug"
	"github.com/AlexxIT/go2rtc/internal/ffmpeg"
	"github.com/AlexxIT/go2rtc/internal/hls"
	"github.com/AlexxIT/go2rtc/internal/http"
	"github.com/AlexxIT/go2rtc/internal/mjpeg"
	"github.com/AlexxIT/go2rtc/internal/mp4"
	"github.com/AlexxIT/go2rtc/internal/rtsp"
	"github.com/AlexxIT/go2rtc/internal/streams"
	"github.com/AlexxIT/go2rtc/internal/webrtc"
	"github.com/AlexxIT/go2rtc/internal/xiaomi"
	"github.com/AlexxIT/go2rtc/pkg/shell"
)

const page = "ptz.html"

func main() {
	app.Version = "1.10.0"

	useConfigNextToExe()

	app.Init()
	api.Init()
	ws.Init()
	streams.Init()

	http.Init()
	rtsp.Init()
	webrtc.Init()

	mp4.Init()
	hls.Init()
	mjpeg.Init()

	ffmpeg.Init()
	xiaomi.Init()
	debug.Init()

	go openBrowser()

	shell.RunUntilSignal()
}

// useConfigNextToExe adds "-config <exe dir>/go2rtc.yaml" unless a config was passed explicitly.
func useConfigNextToExe() {
	args := os.Args[1:]
	if slices.Contains(args, "-c") || slices.Contains(args, "-config") || slices.Contains(args, "--config") {
		return
	}

	exe, err := os.Executable()
	if err != nil {
		return
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}

	os.Args = append(os.Args, "-config", filepath.Join(filepath.Dir(exe), "go2rtc.yaml"))
}

// openBrowser waits until the API port accepts connections, then opens the PTZ page.
func openBrowser() {
	if api.Port == 0 {
		return // API is disabled in config
	}

	addr := fmt.Sprintf("127.0.0.1:%d", api.Port)
	for i := 0; i < 50; i++ {
		if conn, err := net.DialTimeout("tcp", addr, time.Second); err == nil {
			_ = conn.Close()
			break
		}
		time.Sleep(200 * time.Millisecond)
	}

	url := fmt.Sprintf("http://localhost:%d/%s", api.Port, page)

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		fmt.Println("open " + url + " in your browser")
	}
}
