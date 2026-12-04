package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var (
	logInfo  = log.New(os.Stdout, "[INFO] ", log.Ldate|log.Ltime|log.Lshortfile)
	logWarn  = log.New(os.Stdout, "[WARN] ", log.Ldate|log.Ltime|log.Lshortfile)
	logError = log.New(os.Stderr, "[ERROR] ", log.Ldate|log.Ltime|log.Lshortfile)

	pidFile         string
	serverLogWriter *rotatingWriter
)

func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		logInfo.Printf("%s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		next(w, r)
		logInfo.Printf("%s %s done (%v)", r.Method, r.URL.Path, time.Since(start))
	}
}

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

var (
	runPath string
	dataDir string
)

var configFile string

func init() {
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	runPath = filepath.Dir(exe)
	dataDir = filepath.Join(runPath, "..", "data")
	pidFile = filepath.Join(dataDir, "frpc.pid")
	configFile = filepath.Join(dataDir, "frpc.type")
	err = os.MkdirAll(dataDir, 0755)
	if err != nil {
		return
	}
	setupLogging(filepath.Join(runPath, "..", "log", "server.log"))
	logInfo.Printf("程序目录: %s", runPath)
	logInfo.Printf("数据目录: %s", dataDir)
}

func setupLogging(logPath string) {
	writer, err := newRotatingWriter(logPath, serverLogMaxBytes, maxLogBackups)
	if err != nil {
		return
	}
	serverLogWriter = writer
	logInfo.SetOutput(io.MultiWriter(os.Stdout, writer))
	logWarn.SetOutput(io.MultiWriter(os.Stdout, writer))
	logError.SetOutput(io.MultiWriter(os.Stderr, writer))
}

func writeJSON(w http.ResponseWriter, code int, msg string, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	resp := Response{Code: code, Msg: msg, Data: data}
	if data == nil {
		resp.Data = struct{}{}
	}
	body, _ := json.Marshal(resp)
	w.WriteHeader(code)
	w.Write(body)
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func handleConfigToml(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(dataDir, "frpc.toml")
	switch r.Method {
	case http.MethodPost:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeJSON(w, 400, err.Error(), nil)
			return
		}

		restart := false
		switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get("restart"))) {
		case "1", "true", "yes":
			restart = true
		}
		_, wasRunning := resolveFrpcRunning()
		if wasRunning && !restart {
			writeJSON(w, http.StatusConflict, "frpc 运行中，请先停止或使用「保存并重启」", nil)
			return
		}

		if err := writeFileAtomic(path, body, 0644); err != nil {
			logError.Printf("write %s: %v", path, err)
			writeJSON(w, 500, err.Error(), nil)
			return
		}
		logInfo.Printf("saved %s (%d bytes)", path, len(body))

		if restart {
			if wasRunning {
				if pid, _, err := stopFrpc(); err != nil {
					logError.Printf("stop frpc for restart: %v", err)
					writeJSON(w, 500, "配置已保存，但停止旧进程失败: "+err.Error(), nil)
					return
				} else if pid > 0 {
					logInfo.Printf("stopped frpc (pid %d) for restart", pid)
				}
			}
			pid, err := startFrpc("toml")
			if err != nil {
				logError.Printf("restart frpc (toml): %v", err)
				writeJSON(w, 500, "配置已保存，但启动失败: "+err.Error(), nil)
				return
			}
			msg := "已保存并启动"
			if wasRunning {
				msg = "已保存并重启"
			}
			logInfo.Printf("%s (toml), pid %d", msg, pid)
			writeJSON(w, 200, msg, map[string]interface{}{"pid": pid})
			return
		}

		writeJSON(w, 200, "成功", nil)
	case http.MethodGet:
		body, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				writeJSON(w, 200, "成功", "")
				return
			}
			logError.Printf("read %s: %v", path, err)
			writeJSON(w, 500, err.Error(), nil)
			return
		}
		logInfo.Printf("read %s (%d bytes)", path, len(body))
		writeJSON(w, 200, "成功", string(body))
	default:
		writeJSON(w, 405, "method not allowed", nil)
	}
}

func handleConfigJson(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(dataDir, "frpc.json")
	switch r.Method {
	case http.MethodPost:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeJSON(w, 400, err.Error(), nil)
			return
		}
		if !json.Valid(body) {
			logWarn.Println("invalid json received")
			writeJSON(w, 400, "invalid json", nil)
			return
		}
		var cfg map[string]interface{}
		if err := json.Unmarshal(body, &cfg); err != nil {
			writeJSON(w, 400, "invalid json", nil)
			return
		}
		out, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			writeJSON(w, 500, err.Error(), nil)
			return
		}

		restart := false
		switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get("restart"))) {
		case "1", "true", "yes":
			restart = true
		}
		_, wasRunning := resolveFrpcRunning()
		if wasRunning && !restart {
			writeJSON(w, http.StatusConflict, "frpc 运行中，请先停止或使用「保存并重启」", nil)
			return
		}

		if err := writeFileAtomic(path, out, 0644); err != nil {
			logError.Printf("write %s: %v", path, err)
			writeJSON(w, 500, err.Error(), nil)
			return
		}
		logInfo.Printf("saved %s (%d bytes)", path, len(out))

		if restart {
			if wasRunning {
				if pid, _, err := stopFrpc(); err != nil {
					logError.Printf("stop frpc for restart: %v", err)
					writeJSON(w, 500, "配置已保存，但停止旧进程失败: "+err.Error(), nil)
					return
				} else if pid > 0 {
					logInfo.Printf("stopped frpc (pid %d) for restart", pid)
				}
			}
			pid, err := startFrpc("json")
			if err != nil {
				logError.Printf("restart frpc: %v", err)
				writeJSON(w, 500, "配置已保存，但启动失败: "+err.Error(), nil)
				return
			}
			msg := "已保存并启动"
			if wasRunning {
				msg = "已保存并重启"
			}
			logInfo.Printf("%s, pid %d", msg, pid)
			writeJSON(w, 200, msg, map[string]interface{}{"pid": pid})
			return
		}

		writeJSON(w, 200, "成功", nil)
	case http.MethodGet:
		body, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				writeJSON(w, 200, "成功", defaultFrpcConfig())
				return
			}
			logError.Printf("read %s: %v", path, err)
			writeJSON(w, 500, err.Error(), nil)
			return
		}
		if len(body) == 0 {
			writeJSON(w, 200, "成功", defaultFrpcConfig())
			return
		}
		var cfg map[string]interface{}
		if err := json.Unmarshal(body, &cfg); err != nil {
			logError.Printf("parse %s: %v", path, err)
			writeJSON(w, 500, "invalid config file", nil)
			return
		}
		logInfo.Printf("read %s (%d bytes)", path, len(body))
		writeJSON(w, 200, "成功", cfg)
	default:
		writeJSON(w, 405, "method not allowed", nil)
	}
}

func defaultFrpcConfig() map[string]interface{} {
	return map[string]interface{}{
		"serverAddr":    "",
		"serverPort":    15443,
		"auth":          map[string]interface{}{"token": ""},
		"loginFailExit": false,
		"proxies": []map[string]interface{}{
			{
				"name":       "localTest",
				"type":       "tcp",
				"localIP":    "127.0.0.1",
				"localPort":  80,
				"remotePort": 39011,
			},
		},
	}
}

func handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, "method not allowed", nil)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, 400, err.Error(), nil)
		return
	}
	var params struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(body, &params); err != nil {
		writeJSON(w, 400, err.Error(), nil)
		return
	}
	if params.Type == "" {
		params.Type = "json"
	}
	if params.Type != "json" && params.Type != "toml" {
		writeJSON(w, 400, "type must be json or toml", nil)
		return
	}
	if pid, running := resolveFrpcRunning(); running {
		logInfo.Printf("stopping previous frpc (pid %d)", pid)
		if _, _, err := stopFrpc(); err != nil {
			logError.Printf("stop previous frpc: %v", err)
			writeJSON(w, 500, err.Error(), nil)
			return
		}
	}
	frpcPid, err := startFrpc(params.Type)
	if err != nil {
		logError.Println(err)
		writeJSON(w, 500, err.Error(), nil)
		return
	}
	writeJSON(w, 200, "成功", map[string]interface{}{"pid": frpcPid})
}

func startFrpc(configType string) (int, error) {
	frpcPath, err := findFrpc(runPath)
	if err != nil {
		return 0, err
	}
	configPath := filepath.Join(dataDir, "frpc."+configType)
	if _, err := os.Stat(configPath); err != nil {
		return 0, fmt.Errorf("config not found: %s", configPath)
	}
	absConfig, err := filepath.Abs(configPath)
	if err != nil {
		absConfig = configPath
	}

	frpcLog := filepath.Join(dataDir, "frpc.log")
	logWriter, err := newRotatingWriter(frpcLog, frpcLogMaxBytes, maxLogBackups)
	if err != nil {
		return 0, fmt.Errorf("open %s: %w", frpcLog, err)
	}

	logInfo.Printf("executing %s -c %s", frpcPath, absConfig)
	cmd := exec.Command(frpcPath, "-c", absConfig)
	cmd.Dir = dataDir
	cmd.Stdout = logWriter
	cmd.Stderr = logWriter
	if err := cmd.Start(); err != nil {
		logWriter.Close()
		return 0, fmt.Errorf("start %s: %w", frpcPath, err)
	}

	frpcPid := cmd.Process.Pid
	writePid(frpcPid)
	saveConfigType(configType)
	go func() {
		defer logWriter.Close()
		if err := cmd.Wait(); err != nil {
			logWarn.Printf("frpc exited: %v", err)
		}
		if current, err := readPid(); err == nil && current == frpcPid {
			if _, ok := findFrpcProcessPID(); !ok {
				removePid()
			}
		}
	}()

	logInfo.Printf("frpc started (pid %d), log: %s", frpcPid, frpcLog)
	return frpcPid, nil
}

func stopFrpc() (int, bool, error) {
	pid, running := resolveFrpcRunning()
	if !running {
		removePid()
		return 0, false, nil
	}
	if err := killPid(pid); err != nil {
		return pid, true, err
	}
	waitForProcessExit(pid, 3*time.Second)
	removePid()
	return pid, true, nil
}

func waitForProcessExit(pid int, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if !isProcessRunning(pid) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode()&0111 != 0
}

func needRefreshFrpcCopy(source, target string) bool {
	srcInfo, err := os.Stat(source)
	if err != nil {
		return true
	}
	dstInfo, err := os.Stat(target)
	if err != nil {
		return true
	}
	if srcInfo.Size() != dstInfo.Size() {
		return true
	}
	if srcInfo.ModTime().After(dstInfo.ModTime()) {
		return true
	}
	return !isExecutable(target)
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, data, 0755); err != nil {
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return err
	}
	if srcInfo, err := os.Stat(src); err == nil {
		_ = os.Chtimes(dst, srcInfo.ModTime(), srcInfo.ModTime())
	}
	return nil
}

func materializeFrpc(source string) (string, error) {
	target := filepath.Join(dataDir, "frpc")
	if needRefreshFrpcCopy(source, target) {
		if err := copyFile(source, target); err != nil {
			return "", fmt.Errorf("copy frpc to data: %w", err)
		}
		logInfo.Printf("materialized frpc at %s (package bin is read-only)", target)
	}
	if err := os.Chmod(target, 0755); err != nil {
		return "", fmt.Errorf("chmod %s: %w", target, err)
	}
	return target, nil
}

func findFrpc(dir string) (string, error) {
	source := filepath.Join(dir, "frpc")
	if _, err := os.Stat(source); os.IsNotExist(err) {
		source = filepath.Join(dir, "frpc.exe")
		if _, err := os.Stat(source); os.IsNotExist(err) {
			return "", fmt.Errorf("bin/frpc not found in %s", dir)
		}
	}
	if runtime.GOOS == "windows" {
		return source, nil
	}
	if isExecutable(source) {
		return source, nil
	}
	return materializeFrpc(source)
}

func readPid() (int, error) {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return 0, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, err
	}
	return pid, nil
}

func saveConfigType(t string) {
	os.WriteFile(configFile, []byte(t), 0644)
}

func readConfigType() string {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return "json"
	}
	return string(data)
}

func writePid(pid int) error {
	return os.WriteFile(pidFile, []byte(strconv.Itoa(pid)), 0644)
}

func removePid() {
	os.Remove(pidFile)
}

func killPid(pid int) error {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("taskkill", "/F", "/PID", strconv.Itoa(pid))
		output, err := cmd.CombinedOutput()
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				code := exitErr.ExitCode()
				if code == 128 || code == 1 {
					logWarn.Printf("process %d already exited", pid)
					return nil
				}
			}
			return fmt.Errorf("taskkill: %s: %v", string(output), err)
		}
		return nil
	}
	return killProcessSIGKILL(pid)
}

func isProcessRunning(pid int) bool {
	if pid <= 0 {
		return false
	}
	return signalProcess0(pid)
}

// findFrpcProcessPID scans /proc for our frpc client (fallback when pid file is stale).
func findFrpcProcessPID() (int, bool) {
	if runtime.GOOS == "windows" {
		return 0, false
	}
	dataDirSlash := filepath.ToSlash(dataDir) + "/"
	legacyRunConfig := filepath.Join(dataDir, "frpc.run.")
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, false
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		cmdline, err := os.ReadFile(filepath.Join("/proc", e.Name(), "cmdline"))
		if err != nil {
			continue
		}
		s := strings.ReplaceAll(string(cmdline), "\x00", " ")
		if !strings.Contains(s, "frpc") {
			continue
		}
		if strings.Contains(s, legacyRunConfig) ||
			strings.Contains(s, dataDirSlash+"frpc.json") ||
			strings.Contains(s, dataDirSlash+"frpc.toml") {
			return pid, true
		}
	}
	return 0, false
}

func resolveFrpcRunning() (pid int, running bool) {
	pid, err := readPid()
	if err == nil && isProcessRunning(pid) {
		return pid, true
	}
	if fpid, ok := findFrpcProcessPID(); ok {
		writePid(fpid)
		return fpid, true
	}
	if err == nil {
		removePid()
	}
	return 0, false
}

func handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, "method not allowed", nil)
		return
	}
	pid, running, err := stopFrpc()
	if err != nil {
		logError.Printf("kill pid %d: %v", pid, err)
		writeJSON(w, 500, err.Error(), nil)
		return
	}
	if !running {
		writeJSON(w, 200, "没有正在运行的 frpc", nil)
		return
	}
	logInfo.Printf("killed frpc (pid %d)", pid)
	writeJSON(w, 200, "成功", nil)
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, "method not allowed", nil)
		return
	}
	pid, running := resolveFrpcRunning()
	resp := map[string]interface{}{"running": running, "configType": readConfigType()}
	if running {
		resp["pid"] = pid
	}
	writeJSON(w, 200, "success", resp)
}

func handleLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, "method not allowed", nil)
		return
	}
	tailBytes := int64(defaultLogTailBytes)
	if raw := r.URL.Query().Get("tail"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n <= 0 {
			writeJSON(w, 400, "invalid tail size", nil)
			return
		}
		if n > maxLogTailBytes {
			n = maxLogTailBytes
		}
		tailBytes = n
	}
	frpcLog := filepath.Join(dataDir, "frpc.log")
	body, err := readFileTail(frpcLog, tailBytes)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, 200, "成功", "")
			return
		}
		logError.Printf("read %s: %v", frpcLog, err)
		writeJSON(w, 500, err.Error(), nil)
		return
	}
	writeJSON(w, 200, "成功", body)
}

func main() {
	if serverLogWriter != nil {
		defer serverLogWriter.Close()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/frpc/config/toml", loggingMiddleware(handleConfigToml))
	mux.HandleFunc("/frpc/config/json", loggingMiddleware(handleConfigJson))
	mux.HandleFunc("/frpc/run", loggingMiddleware(handleRun))
	mux.HandleFunc("/frpc/stop", loggingMiddleware(handleStop))
	mux.HandleFunc("/frpc/status", loggingMiddleware(handleStatus))
	mux.HandleFunc("/frpc/log", loggingMiddleware(handleLog))

	bindAddr := os.Getenv("FRPC_BIND_ADDR")
	if bindAddr == "" {
		bindAddr = "127.0.0.1:15443"
	}

	srv := &http.Server{Addr: bindAddr, Handler: mux}
	go func() {
		logInfo.Printf("server starting on %s", bindAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logError.Println(err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit
	logInfo.Println("server shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logError.Println(err)
	}
}
