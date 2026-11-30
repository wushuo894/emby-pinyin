package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/wushuo894/emby-pinyin/internal/config"
	"github.com/wushuo894/emby-pinyin/internal/emby"
	"github.com/wushuo894/emby-pinyin/internal/logging"
	"github.com/wushuo894/emby-pinyin/internal/model"
	"github.com/wushuo894/emby-pinyin/internal/web"
)

// Version 是 Go 重构版本的服务版本号，可通过构建参数覆盖。
var Version = "3.0.0"

// App 聚合配置、Emby 客户端、任务和 HTTP 路由。
type App struct {
	config     *config.Store
	logs       *logging.Store
	client     *emby.Client
	tasks      *emby.TaskManager
	webRoot    string
	scheduler  *cron.Cron
	scheduleMu sync.Mutex
}

// New 创建应用并加载 CONFIG 目录下的配置文件。
func New() (*App, error) {
	store, err := config.New()
	if err != nil {
		return nil, err
	}
	logs := logging.New(128)
	client := emby.NewClient(store, logs)
	return &App{
		config:  store,
		logs:    logs,
		client:  client,
		tasks:   emby.NewTaskManager(client, logs),
		webRoot: resolveWebRoot(),
	}, nil
}

// StartSchedule 根据最新配置创建或停止定时任务。
func (a *App) StartSchedule() {
	a.scheduleMu.Lock()
	defer a.scheduleMu.Unlock()
	if a.scheduler != nil {
		a.scheduler.Stop()
		a.scheduler = nil
	}
	cfg := a.config.Get()
	if !cfg.Cron || strings.TrimSpace(cfg.CronStr) == "" {
		a.logs.Info("schedule", "定时任务未开启")
		return
	}
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	scheduler := cron.New(cron.WithParser(parser))
	if _, err := scheduler.AddFunc(cfg.CronStr, a.runScheduledTask); err != nil {
		a.logs.Error("schedule", "定时任务启动失败: %v", err)
		return
	}
	scheduler.Start()
	a.scheduler = scheduler
	a.logs.Info("schedule", "定时任务已开启 %s", cfg.CronStr)
}

// StopSchedule 释放 cron goroutine，供优雅退出使用。
func (a *App) StopSchedule() {
	a.scheduleMu.Lock()
	defer a.scheduleMu.Unlock()
	if a.scheduler != nil {
		a.scheduler.Stop()
		a.scheduler = nil
	}
}

func (a *App) runScheduledTask() {
	views, err := a.client.GetViews(context.Background())
	if err != nil {
		a.logs.Error("schedule", "获取媒体库失败: %v", err)
		return
	}
	cfg := a.config.Get()
	selected := make([]model.View, 0, len(cfg.CronIDs))
	ids := make(map[string]struct{}, len(cfg.CronIDs))
	for _, id := range cfg.CronIDs {
		ids[id] = struct{}{}
	}
	for _, view := range views {
		if _, ok := ids[view.ID]; ok {
			selected = append(selected, view)
		}
	}
	if err := a.tasks.Start(selected); err != nil {
		a.logs.Warn("schedule", "%v", err)
	}
}

// Handler 返回带 IP 限制和静态文件回退的 HTTP 处理器。
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/config", a.handleConfig)
	mux.HandleFunc("/api/views", a.handleViews)
	mux.HandleFunc("/api/pinyin", a.handlePinyin)
	mux.HandleFunc("/api/status", a.handleStatus)
	mux.HandleFunc("/api/logs", a.handleLogs)
	mux.HandleFunc("/api/version", a.handleVersion)
	mux.HandleFunc("/api/web_hook", a.handleWebhook)
	mux.HandleFunc("/", a.handleStatic)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,DELETE,OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if a.config.Get().IsInnerIP && !isPrivateIP(remoteIP(r)) {
			a.writeResult(w, http.StatusNotFound, "404 Not Found", nil)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (a *App) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.writeResult(w, http.StatusOK, "success", a.config.Get())
	case http.MethodPost:
		var next model.Config
		if err := decodeJSON(r, &next); err != nil {
			a.writeResult(w, http.StatusBadRequest, err.Error(), nil)
			return
		}
		if err := a.config.Update(next); err != nil {
			a.writeResult(w, http.StatusInternalServerError, "保存配置失败: "+err.Error(), nil)
			return
		}
		a.client.ResetAdmin()
		a.StartSchedule()
		a.writeResult(w, http.StatusOK, "修改成功", nil)
	default:
		a.methodNotAllowed(w)
	}
}

func (a *App) handleViews(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.methodNotAllowed(w)
		return
	}
	views, err := a.client.GetViews(r.Context())
	if err != nil {
		a.writeResult(w, http.StatusBadGateway, err.Error(), nil)
		return
	}
	a.writeResult(w, http.StatusOK, "success", views)
}

func (a *App) handlePinyin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.methodNotAllowed(w)
		return
	}
	var views []model.View
	if err := decodeJSON(r, &views); err != nil {
		a.writeResult(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if err := a.tasks.Start(views); err != nil {
		a.writeResult(w, http.StatusConflict, err.Error(), nil)
		return
	}
	a.writeResult(w, http.StatusOK, "任务已开始", nil)
}

func (a *App) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.methodNotAllowed(w)
		return
	}
	a.writeResult(w, http.StatusOK, "success", a.tasks.Status())
}

func (a *App) handleLogs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.writeResult(w, http.StatusOK, "success", a.logs.Entries())
	case http.MethodDelete:
		a.logs.Clear()
		a.writeResult(w, http.StatusOK, "success", nil)
	default:
		a.methodNotAllowed(w)
	}
}

func (a *App) handleVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.methodNotAllowed(w)
		return
	}
	a.writeResult(w, http.StatusOK, "success", Version)
}

func (a *App) handleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.methodNotAllowed(w)
		return
	}
	var payload struct {
		Item map[string]any `json:"Item"`
	}
	if err := decodeJSON(r, &payload); err != nil || payload.Item == nil {
		a.writeResult(w, http.StatusBadRequest, "webhook 缺少 Item", nil)
		return
	}
	a.logs.Info("webhook", "收到 Emby webhook")
	go func(item map[string]any) {
		if err := a.client.PinyinWebhook(context.Background(), item); err != nil {
			a.logs.Error("webhook", "%v", err)
		}
	}(payload.Item)
	a.writeResult(w, http.StatusOK, "success", nil)
}

func (a *App) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}
	index := filepath.Join(a.webRoot, "index.html")
	if _, err := os.Stat(index); err != nil {
		a.serveEmbedded(w, r)
		return
	}
	requested := filepath.Join(a.webRoot, filepath.Clean(r.URL.Path))
	if info, err := os.Stat(requested); err == nil && !info.IsDir() {
		http.ServeFile(w, r, requested)
		return
	}
	http.ServeFile(w, r, index)
}

// serveEmbedded 从二进制内置资源中读取页面，保证发布包可以单独运行。
func (a *App) serveEmbedded(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(filepath.Clean(r.URL.Path), "/")
	if name == "" || name == "." {
		name = "index.html"
	}
	name = filepath.ToSlash(filepath.Join("public", name))
	file, err := web.Files.Open(name)
	if err != nil {
		name = "public/index.html"
		file, err = web.Files.Open(name)
		if err != nil {
			http.Error(w, "前端资源未构建", http.StatusNotFound)
			return
		}
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		http.Error(w, "前端资源读取失败", http.StatusInternalServerError)
		return
	}
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "前端资源读取失败", http.StatusInternalServerError)
		return
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), bytes.NewReader(data))
}

func (a *App) writeResult(w http.ResponseWriter, status int, message string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(model.Result[any]{Code: status, Message: message, Data: data})
}

func (a *App) methodNotAllowed(w http.ResponseWriter) {
	a.writeResult(w, http.StatusMethodNotAllowed, "method not allowed", nil)
}

func decodeJSON(r *http.Request, value any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 10<<20))
	if err := decoder.Decode(value); err != nil {
		return errors.New("请求体不是有效 JSON")
	}
	return nil
}

func resolveWebRoot() string {
	if root := os.Getenv("WEB_ROOT"); root != "" {
		return root
	}
	for _, candidate := range []string{"dist", "emby-pinyin-ui/dist", "/app/dist"} {
		if _, err := os.Stat(filepath.Join(candidate, "index.html")); err == nil {
			return candidate
		}
	}
	return "emby-pinyin-ui/dist"
}

func remoteIP(r *http.Request) net.IP {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return nil
	}
	return net.ParseIP(host)
}

// isPrivateIP 复刻原项目的内网访问限制，兼容 IPv4 和 IPv6。
func isPrivateIP(ip net.IP) bool {
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast())
}

// ListenAndServe 使用统一的超时配置启动 HTTP 服务。
func (a *App) ListenAndServe(ctx context.Context, port string) error {
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           a.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	a.StartSchedule()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
		a.StopSchedule()
	}()
	a.logs.Info("server", "服务启动于 :%s，配置文件 %s", port, a.config.Path())
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("HTTP 服务异常: %w", err)
	}
	return nil
}
