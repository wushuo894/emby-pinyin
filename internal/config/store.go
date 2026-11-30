package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wushuo894/emby-pinyin/internal/model"
)

// Store 负责配置文件的读取、校验和线程安全更新。
type Store struct {
	mu   sync.RWMutex
	path string
	cfg  model.Config
}

// New 从 CONFIG 环境变量读取配置目录，并确保配置文件存在。
func New() (*Store, error) {
	dir := os.Getenv("CONFIG")
	if dir == "" {
		dir = "config"
	}
	path := filepath.Join(dir, "config.json")
	store := &Store{path: path, cfg: model.DefaultConfig()}
	if err := store.load(); err != nil {
		return nil, err
	}
	return store, nil
}

// Get 返回配置快照，避免调用方在后台任务中持有可变切片。
func (s *Store) Get() model.Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cfg := s.cfg
	cfg.CronIDs = append([]string(nil), s.cfg.CronIDs...)
	if cfg.CronIDs == nil {
		cfg.CronIDs = []string{}
	}
	return cfg
}

// Update 规范化并持久化新配置。
func (s *Store) Update(next model.Config) error {
	next.Host = normalizeHost(next.Host)
	if next.CronStr == "" {
		next.CronStr = "0 1 * * *"
	}
	if next.PinyinMode == "" {
		next.PinyinMode = "PINYIN"
	}
	if next.CronIDs == nil {
		next.CronIDs = []string{}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := writeJSON(s.path, next); err != nil {
		return err
	}
	s.cfg = next
	return nil
}

// Path 返回当前配置文件路径，便于日志与运维排查。
func (s *Store) Path() string { return s.path }

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		if err := writeJSON(s.path, s.cfg); err != nil {
			return err
		}
		return nil
	}
	if err != nil {
		return err
	}
	var loaded model.Config
	if err := json.Unmarshal(data, &loaded); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}
	if loaded.CronStr == "" {
		loaded.CronStr = s.cfg.CronStr
	}
	if loaded.PinyinMode == "" {
		loaded.PinyinMode = s.cfg.PinyinMode
	}
	loaded.Host = normalizeHost(loaded.Host)
	if loaded.CronIDs == nil {
		loaded.CronIDs = []string{}
	}
	s.cfg = loaded
	return nil
}

// normalizeHost 将用户输入转换成 Emby API 所需的基础 URL。
func normalizeHost(host string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	if !strings.HasPrefix(host, "http://") && !strings.HasPrefix(host, "https://") {
		host = "http://" + host
	}
	return strings.TrimRight(host, "/")
}

// writeJSON 使用临时文件替换，降低进程中断造成配置半写入的概率。
func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
