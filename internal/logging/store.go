package logging

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/wushuo894/emby-pinyin/internal/model"
)

// Store 同时写入标准输出和内存环形日志，供容器日志与页面查看。
type Store struct {
	mu      sync.RWMutex
	entries []model.LogEntry
	max     int
}

// New 创建固定容量的日志存储。
func New(max int) *Store {
	if max < 1 {
		max = 128
	}
	return &Store{max: max, entries: make([]model.LogEntry, 0, max)}
}

// Entries 返回按写入顺序排列的日志快照。
func (s *Store) Entries() []model.LogEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.LogEntry(nil), s.entries...)
}

// Clear 清空页面中的历史日志。
func (s *Store) Clear() {
	s.mu.Lock()
	s.entries = s.entries[:0]
	s.mu.Unlock()
}

func (s *Store) write(level, logger, format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	entry := model.LogEntry{
		Message:    fmt.Sprintf("%s %s %s - %s", time.Now().Format("2006-01-02 15:04:05"), level, logger, message),
		Level:      level,
		LoggerName: logger,
	}
	s.mu.Lock()
	if len(s.entries) >= s.max {
		copy(s.entries, s.entries[1:])
		s.entries = s.entries[:s.max-1]
	}
	s.entries = append(s.entries, entry)
	s.mu.Unlock()
	log.New(os.Stdout, "", 0).Println(entry.Message)
}

// Debug 记录调试信息。
func (s *Store) Debug(logger, format string, args ...any) { s.write("DEBUG", logger, format, args...) }

// Info 记录普通运行信息。
func (s *Store) Info(logger, format string, args ...any) { s.write("INFO", logger, format, args...) }

// Warn 记录可恢复的异常状态。
func (s *Store) Warn(logger, format string, args ...any) { s.write("WARN", logger, format, args...) }

// Error 记录错误信息。
func (s *Store) Error(logger, format string, args ...any) { s.write("ERROR", logger, format, args...) }
