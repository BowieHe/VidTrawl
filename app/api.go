package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
)

type downloadRequest struct {
	URL     string `json:"url"`
	Referer string `json:"referer"`
	Origin  string `json:"origin"`
	UA      string `json:"ua"`
	Cookie  string `json:"cookie"`
	Title   string `json:"title"`
}

func (a *app) startAPI() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", a.handleHealth)
	mux.HandleFunc("/download", a.handleDownload)
	mux.HandleFunc("/status", a.handleStatus)

	ln, err := net.Listen("tcp", "127.0.0.1:17890")
	if err != nil {
		a.setNotice("本地 API 启动失败：" + err.Error())
		return
	}
	a.setNotice("本地 API 已就绪：127.0.0.1:17890")
	go func() {
		if err := http.Serve(ln, withCORS(mux)); err != nil {
			a.setNotice("本地 API 已停止：" + err.Error())
		}
	}()
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Private-Network", "true")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (a *app) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "app": "VidTrawl", "version": "0.1.0"})
}

func (a *app) handleDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "read"})
		return
	}
	var req downloadRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "json"})
		return
	}
	req.URL = strings.TrimSpace(req.URL)
	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "url must be http(s)"})
		return
	}
	t, added := a.addTask(req)
	if !added {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "duplicate", "id": t.ID})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": t.ID})
}

func (a *app) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method"})
		return
	}
	a.mu.Lock()
	list := append([]Task(nil), a.list...)
	a.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tasks": list})
}
