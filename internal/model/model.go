package model

// Config 保存服务连接、排序方式和定时任务设置。
type Config struct {
	Host       string   `json:"host"`
	Key        string   `json:"key"`
	Debug      bool     `json:"debug"`
	Cron       bool     `json:"cron"`
	CronStr    string   `json:"cronStr"`
	PinyinMode string   `json:"pinyinMode"`
	IsInnerIP  bool     `json:"isInnerIP"`
	CronIDs    []string `json:"cronIds"`
}

// DefaultConfig 返回首次启动时使用的安全默认值。
func DefaultConfig() Config {
	return Config{
		CronStr:    "0 1 * * *",
		PinyinMode: "PINYIN",
		CronIDs:    []string{},
	}
}

// View 是 Emby 媒体库在管理页面中的最小表示。
type View struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Cron bool   `json:"cron"`
}

// Status 描述后台拼音任务的实时进度。
type Status struct {
	Total   int64 `json:"total"`
	Current int64 `json:"current"`
	Loading bool  `json:"loading"`
	Start   bool  `json:"start"`
}

// LogEntry 是前端日志面板需要的结构。
type LogEntry struct {
	Message    string `json:"message"`
	Level      string `json:"level"`
	LoggerName string `json:"loggerName"`
}

// Result 统一封装所有 API 响应，保持旧前端接口兼容。
type Result[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
}
