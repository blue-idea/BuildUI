package agent

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"buildui/internal/config"
	"buildui/internal/errs"
	"buildui/internal/sysutil"
	"buildui/internal/verification/tsc"
	"buildui/internal/workspace"
)

//go:embed expo-check/runtime.js
var expoRuntimeProbe string

var expoHTMLHead = regexp.MustCompile(`(?i)<head\b[^>]*>`)

const expoProbeMarker = `<meta name="buildui-expo-runtime" content="`

func checkNativeWebRuntime(ctx context.Context, root, outputDir string) ([]tsc.DiagnosticItem, error) {
	page, err := os.ReadFile(filepath.Join(outputDir, "index.html"))
	if os.IsNotExist(err) {
		// Expo 的服务端输出模式可能没有可独立运行的根 HTML。
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	browser, err := sysutil.FindHeadlessBrowserBinary()
	if errors.Is(err, sysutil.ErrBrowserUnavailable) {
		log.Printf("Expo Web runtime check skipped: %v", err)
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	message, err := probeExpoWebPage(ctx, browser, outputDir, page)
	if err != nil {
		return nil, err
	}
	if message == "" {
		return nil, nil
	}
	return []tsc.DiagnosticItem{{
		File: workspace.NativeEntry(root), Line: 1, Column: 1, Severity: "error",
		Tool: config.NativeWebRuntimeTool, Message: message,
	}}, nil
}

func probeExpoWebPage(ctx context.Context, browser, outputDir string, page []byte) (string, error) {
	probeCtx, cancel := context.WithTimeout(ctx, config.NativeWebProbeTimeout)
	defer cancel()
	head := expoHTMLHead.FindIndex(page)
	if head == nil {
		return "", errs.NewExternalError("The Expo Web export has no HTML head to verify.", nil)
	}
	// 在应用 bundle 之前安装监听器，再从独立的回环端口加载临时导出。
	script := fmt.Sprintf(`%spending" data-message-limit="%d"><script>%s</script>`, expoProbeMarker, config.NativeWebProbeMessageLimit, expoRuntimeProbe)
	var instrumented bytes.Buffer
	instrumented.Write(page[:head[1]])
	instrumented.WriteString(script)
	instrumented.Write(page[head[1]:])
	files, err := os.OpenRoot(outputDir)
	if err != nil {
		return "", err
	}
	defer files.Close()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	assets := http.FileServerFS(files.FS())
	server := &http.Server{
		ReadHeaderTimeout: config.NativeWebProbeTimeout,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" || r.URL.Path == "/index.html" {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write(instrumented.Bytes())
				return
			}
			assets.ServeHTTP(w, r)
		}),
	}
	go func() { _ = server.Serve(listener) }()
	defer server.Close()
	defer listener.Close()

	profile, err := os.MkdirTemp("", "buildui-browser-profile-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(profile)
	cmd := sysutil.CommandContext(probeCtx, browser, "--headless", "--disable-gpu", "--no-first-run", "--no-default-browser-check",
		"--user-data-dir="+profile, "--dump-dom", "--virtual-time-budget="+config.NativeWebProbeBudgetMS,
		fmt.Sprintf("--window-size=%d,%d", config.NativeWebProbeWidth, config.NativeWebProbeHeight), "http://"+listener.Addr().String()+"/")
	var output expoProbeOutput
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errs.NewExternalError("The browser could not verify the Expo Web preview.", err)
	}
	_, result, found := strings.Cut(string(output), expoProbeMarker)
	if found {
		state, _, _ := strings.Cut(result, `"`)
		if message, isError := strings.CutPrefix(state, "error:"); isError {
			return html.UnescapeString(message), nil
		}
		if state == "ready" {
			return "", nil
		}
	}
	return "", errs.NewExternalError("The browser did not finish loading the Expo Web preview.", nil)
}

// expoProbeOutput 仅保留包含探测状态的 HTML 前缀，避免缓存整个已渲染页面。
type expoProbeOutput []byte

func (out *expoProbeOutput) Write(p []byte) (int, error) {
	n := min(len(p), config.NativeWebProbeOutputLimit-len(*out))
	*out = append(*out, p[:n]...)
	return len(p), nil
}
