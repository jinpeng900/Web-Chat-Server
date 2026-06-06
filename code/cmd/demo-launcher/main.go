package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

func main() {
	appDir, err := executableDir()
	if err != nil {
		fatal(err)
	}
	if err := run(appDir); err != nil {
		fatal(err)
	}
}

func run(appDir string) error {
	logDir := filepath.Join(appDir, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return err
	}
	logFile, err := os.OpenFile(filepath.Join(logDir, "chat-server.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer logFile.Close()

	serverPath := filepath.Join(appDir, "bin", serverName())
	cmd := exec.Command(serverPath)
	cmd.Dir = filepath.Join(appDir, "bin")
	cmd.Env = launcherEnv(appDir)
	cmd.Stdout = logFile
	cmd.Stderr = logFile

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start chat-server: %w", err)
	}
	defer stopProcess(cmd)

	url := publicURL(appDir)
	fmt.Println("Chat demo started.")
	fmt.Println("URL:", url)
	fmt.Println("Log:", filepath.Join(logDir, "chat-server.log"))

	if waitHTTP(url, 8*time.Second) {
		_ = openBrowser(url)
	} else {
		fmt.Println("Server is still starting. Open the URL manually if the browser does not open.")
	}

	waitForExit(cmd)
	return nil
}

func executableDir() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(path), nil
}

func serverName() string {
	if runtime.GOOS == "windows" {
		return "chat-server.exe"
	}
	return "chat-server"
}

func launcherEnv(appDir string) []string {
	env := os.Environ()
	env = appendIfMissing(env, "CHAT_CONFIG", filepath.Join(appDir, "config", "config.yaml"))
	env = appendIfMissing(env, "CHAT_WEB_DIR", filepath.Join(appDir, "web"))
	env = appendIfMissing(env, "CHAT_UPLOAD_DIR", filepath.Join(appDir, "uploads"))
	return env
}

func appendIfMissing(env []string, key string, value string) []string {
	prefix := key + "="
	for _, item := range env {
		if strings.HasPrefix(item, prefix) {
			return env
		}
	}
	return append(env, prefix+value)
}

func publicURL(appDir string) string {
	addr := envValue("CHAT_API_ADDR")
	if addr == "" {
		addr = dotenvValue(filepath.Join(appDir, ".env"), "CHAT_API_ADDR")
	}
	if addr == "" {
		addr = yamlValue(filepath.Join(appDir, "config", "config.yaml"), "server", "api_addr")
	}
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	host, port, ok := strings.Cut(addr, ":")
	if !ok {
		return "http://" + addr + "/"
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + host + ":" + port + "/"
}

func envValue(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func dotenvValue(path string, key string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	prefix := key + "="
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, prefix) {
			return strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, prefix)), `"'`)
		}
	}
	return ""
}

func yamlValue(path string, section string, key string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	current := ""
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasSuffix(line, ":") && !strings.Contains(line, " ") {
			current = strings.TrimSuffix(line, ":")
			continue
		}
		if current != section {
			continue
		}
		name, value, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(name) == key {
			return strings.Trim(strings.TrimSpace(value), `"`)
		}
	}
	return ""
}

func waitHTTP(url string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	client := http.Client{Timeout: 500 * time.Millisecond}
	for time.Now().Before(deadline) {
		resp, err := client.Head(url)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 500 {
				return true
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	return false
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}

func waitForExit(cmd *exec.Cmd) {
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	select {
	case <-signals:
		stopProcess(cmd)
		<-done
	case err := <-done:
		if err != nil {
			fmt.Println("chat-server exited:", err)
		}
	}
}

func stopProcess(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = cmd.Process.Signal(os.Interrupt)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "chat-demo:", err)
	fmt.Fprintln(os.Stderr, "Press Enter to exit.")
	_, _ = fmt.Scanln()
	os.Exit(1)
}
