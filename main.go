package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

var (
	port       = envInt("PORT", 8080)
	staticDir  = findStaticDir()
	watchFiles = []string{"index.html", "style.css", "app.js"}
)

// findStaticDir returns the web/ directory path.
// Tries <executable_dir>/web first (double-click / distributed use),
// then <working_dir>/web (for go run).
func findStaticDir() string {
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Join(filepath.Dir(exe), "web")
		if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
			return dir
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	return filepath.Join(wd, "web")
}

func envInt(key string, def int) int {
	if s := os.Getenv(key); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			return v
		}
	}
	return def
}

// -------- helpers --------

func jsonResp(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func staticFile(w http.ResponseWriter, r *http.Request, filename string) {
	path := filepath.Join(staticDir, filename)
	data, err := os.ReadFile(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ext := filepath.Ext(filename)
	ct := "application/octet-stream"
	switch ext {
	case ".html":
		ct = "text/html; charset=utf-8"
	case ".css":
		ct = "text/css; charset=utf-8"
	case ".js":
		ct = "application/javascript; charset=utf-8"
	case ".json":
		ct = "application/json; charset=utf-8"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(200)
	w.Write(data)
}

func cors(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// -------- file watch --------

func fileVersion() string {
	var v uint64
	for _, f := range watchFiles {
		info, err := os.Stat(filepath.Join(staticDir, f))
		if err == nil {
			v ^= uint64(info.ModTime().UnixMilli())
		}
	}
	return strconv.FormatUint(v, 10)
}

// -------- local IP --------

func getLocalIPs() (preferred string, all []string) {
	preferred = "127.0.0.1"
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ip4 := ipnet.IP.To4(); ip4 != nil {
				s := ip4.String()
				all = append(all, s)
			}
		}
	}
	// Find preferred outbound IP
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err == nil {
		preferred, _, _ = net.SplitHostPort(conn.LocalAddr().String())
		conn.Close()
	}
	if preferred == "" && len(all) > 0 {
		preferred = all[0]
	}
	return
}

// -------- config --------

func configPath() string {
	return filepath.Join(staticDir, "config.json")
}

func loadConfig() (map[string]any, error) {
	data, err := os.ReadFile(configPath())
	if err != nil {
		return nil, err
	}
	var cfg map[string]any
	err = json.Unmarshal(data, &cfg)
	return cfg, err
}

func saveConfigFile(cfg map[string]any) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(), data, 0644)
}

// -------- preset store --------

func presetsPath() string {
	return filepath.Join(staticDir, "presets.json")
}

func loadPresets() []map[string]any {
	data, err := os.ReadFile(presetsPath())
	if err != nil {
		return []map[string]any{}
	}
	var p []map[string]any
	json.Unmarshal(data, &p)
	if p == nil {
		p = []map[string]any{}
	}
	return p
}

func savePresets(p []map[string]any) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(presetsPath(), data, 0644)
}

func genID() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// -------- handlers --------

func handleIndex(w http.ResponseWriter, r *http.Request) {
	staticFile(w, r, "index.html")
}

func handleWatch(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, 200, map[string]string{"version": fileVersion()})
}

func handleLocalIP(w http.ResponseWriter, r *http.Request) {
	pref, all := getLocalIPs()
	jsonResp(w, 200, map[string]any{"preferred": pref, "all": all})
}

func handleSend(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IP      string `json:"ip"`
		Port    int    `json:"port"`
		Payload string `json:"payload"`
		Mode    string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonResp(w, 400, map[string]string{"error": "invalid JSON"})
		return
	}
	if body.IP == "" || body.Payload == "" {
		jsonResp(w, 400, map[string]string{"error": "ip and payload required"})
		return
	}
	if body.Port < 1 || body.Port > 65535 {
		jsonResp(w, 400, map[string]string{"error": "port must be 1-65535"})
		return
	}

	data := []byte(body.Payload)
	if body.Mode == "hex" {
		h := body.Payload
		// strip spaces
		clean := make([]byte, 0, len(h))
		for _, c := range h {
			if c != ' ' && c != '\n' && c != '\t' {
				clean = append(clean, byte(c))
			}
		}
		decoded, err := hex.DecodeString(string(clean))
		if err != nil {
			jsonResp(w, 400, map[string]string{"error": "invalid hex"})
			return
		}
		data = decoded
	}

	conn, err := net.DialTimeout("udp", net.JoinHostPort(body.IP, strconv.Itoa(body.Port)), 3*time.Second)
	if err != nil {
		jsonResp(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer conn.Close()

	start := time.Now()
	_, err = conn.Write(data)
	if err != nil {
		jsonResp(w, 500, map[string]string{"error": err.Error()})
		return
	}

	// Read response
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	respBuf := make([]byte, 4096)
	n, _ := conn.Read(respBuf)
	elapsed := fmt.Sprintf("%.0fms", float64(time.Since(start).Microseconds())/1000)

	var respHex string
	if n > 0 {
		respHex = hex.EncodeToString(respBuf[:n])
	}

	jsonResp(w, 200, map[string]any{
		"success":  true,
		"sent":     len(data),
		"response": respHex,
		"elapsed":  elapsed,
	})
}

func handleGetConfig(w http.ResponseWriter, r *http.Request) {
	staticFile(w, r, "config.json")
}

func handleSaveConfig(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonResp(w, 400, map[string]string{"error": "invalid JSON"})
		return
	}
	if err := saveConfigFile(body); err != nil {
		jsonResp(w, 500, map[string]string{"error": err.Error()})
		return
	}
	jsonResp(w, 200, map[string]bool{"ok": true})
}

func handleGetPresets(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, 200, loadPresets())
}

func handleCreatePreset(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonResp(w, 400, map[string]string{"error": "invalid JSON"})
		return
	}
	body["id"] = genID()
	presets := loadPresets()
	presets = append(presets, body)
	if err := savePresets(presets); err != nil {
		jsonResp(w, 500, map[string]string{"error": err.Error()})
		return
	}
	jsonResp(w, 201, body)
}

func handleUpdatePreset(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body map[string]any
	json.NewDecoder(r.Body).Decode(&body)
	presets := loadPresets()
	for i, p := range presets {
		if p["id"] == id {
			for k, v := range body {
				presets[i][k] = v
			}
			savePresets(presets)
			jsonResp(w, 200, presets[i])
			return
		}
	}
	jsonResp(w, 404, map[string]string{"error": "preset not found"})
}

func handleDeletePreset(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	presets := loadPresets()
	filtered := make([]map[string]any, 0, len(presets))
	for _, p := range presets {
		if p["id"] != id {
			filtered = append(filtered, p)
		}
	}
	if len(filtered) == len(presets) {
		jsonResp(w, 404, map[string]string{"error": "preset not found"})
		return
	}
	savePresets(filtered)
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(204)
}

func handleOptions(w http.ResponseWriter, r *http.Request) {
	cors(w)
	w.WriteHeader(204)
}

// -------- main --------

func main() {
	mux := http.NewServeMux()

	// Static
	mux.HandleFunc("GET /", handleIndex)
	mux.HandleFunc("GET /style.css", func(w http.ResponseWriter, r *http.Request) { staticFile(w, r, "style.css") })
	mux.HandleFunc("GET /app.js", func(w http.ResponseWriter, r *http.Request) { staticFile(w, r, "app.js") })
	mux.HandleFunc("GET /config.json", func(w http.ResponseWriter, r *http.Request) { staticFile(w, r, "config.json") })

	// API
	mux.HandleFunc("GET /api/watch", handleWatch)
	mux.HandleFunc("GET /api/local-ip", handleLocalIP)
	mux.HandleFunc("POST /api/send", handleSend)
	mux.HandleFunc("GET /api/config", handleGetConfig)
	mux.HandleFunc("POST /api/config", handleSaveConfig)
	mux.HandleFunc("GET /api/presets", handleGetPresets)
	mux.HandleFunc("POST /api/presets", handleCreatePreset)
	mux.HandleFunc("PUT /api/presets/{id}", handleUpdatePreset)
	mux.HandleFunc("DELETE /api/presets/{id}", handleDeletePreset)
	mux.HandleFunc("OPTIONS /", handleOptions)

	// Ensure config.json exists with a default
	if _, err := os.Stat(configPath()); os.IsNotExist(err) {
		defaultCfg := map[string]any{
			"groups": []any{},
		}
		saveConfigFile(defaultCfg)
	}

	_, allIPs := getLocalIPs()
	fmt.Println()
	fmt.Println("  中控面板已启动")
	fmt.Println()
	fmt.Printf("  本机: http://localhost:%d\n", port)
	for _, ip := range allIPs {
		fmt.Printf("  局域网: http://%s:%d\n", ip, port)
	}
	fmt.Println()
	fmt.Println("  Pad 上打开局域网地址即可使用")
	fmt.Println("  编辑 Web 文件后刷新浏览器即可看到变化")
	fmt.Println("  按 Ctrl+C 停止")
	fmt.Println()

	// Auto-open browser (macOS / Linux / Windows)
	go func() {
		time.Sleep(300 * time.Millisecond)
		url := fmt.Sprintf("http://localhost:%d", port)
		switch runtime.GOOS {
		case "darwin":
			exec.Command("open", url).Start()
		case "linux":
			exec.Command("xdg-open", url).Start()
		case "windows":
			exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		}
	}()

	addr := fmt.Sprintf("0.0.0.0:%d", port)

	// Custom listener with SO_REUSEADDR so the port is immediately reusable after exit
	lc := net.ListenConfig{}
	setSocketOpts(&lc)
	ln, err := lc.Listen(context.Background(), "tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{Handler: mux}

	// Graceful shutdown on signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-sigCh
		fmt.Println("\n正在关闭...")
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()

	fmt.Printf("  端口 %d 已设置端口重用，关闭后可立即重启\n", port)
	log.Fatal(srv.Serve(ln))
}
