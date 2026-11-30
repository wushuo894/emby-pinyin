package emby

import (
	"context"
	"errors"
	"sync"

	"github.com/wushuo894/emby-pinyin/internal/logging"
	"github.com/wushuo894/emby-pinyin/internal/model"
)

// TaskManager 保证同一时间只有一个批量排序任务运行。
type TaskManager struct {
	mu      sync.RWMutex
	running bool
	status  model.Status
	client  *Client
	logs    *logging.Store
}

// NewTaskManager 创建任务管理器。
func NewTaskManager(client *Client, logs *logging.Store) *TaskManager {
	return &TaskManager{client: client, logs: logs}
}

// Status 返回当前进度快照。
func (t *TaskManager) Status() model.Status {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.status
}

// Start 在后台启动任务，接口调用方无需等待 Emby 完成全部更新。
func (t *TaskManager) Start(views []model.View) error {
	if len(views) == 0 {
		return errors.New("请至少选择一个媒体库")
	}
	t.mu.Lock()
	if t.running {
		t.mu.Unlock()
		return errors.New("请等待现有任务完成")
	}
	t.running = true
	t.status = model.Status{Loading: true}
	t.mu.Unlock()
	go t.run(append([]model.View(nil), views...))
	return nil
}

func (t *TaskManager) run(views []model.View) {
	defer func() {
		t.mu.Lock()
		t.running = false
		t.status.Loading = false
		t.status.Start = false
		t.mu.Unlock()
	}()
	ctx := context.Background()
	if names := viewNames(views); names != "" {
		t.logs.Info("task", "%s", names)
	}
	items := make([]map[string]any, 0)
	for _, view := range views {
		viewItems, err := t.client.GetItems(ctx, view.ID)
		if err != nil {
			t.logs.Error("task", "获取媒体库 %s 失败: %v", view.Name, err)
			return
		}
		items = append(items, viewItems...)
	}
	t.mu.Lock()
	t.status.Total = int64(len(items))
	t.status.Loading = false
	t.status.Start = true
	t.mu.Unlock()
	for _, item := range items {
		t.mu.Lock()
		t.status.Current++
		t.mu.Unlock()
		if _, err := t.client.PinyinItem(ctx, item); err != nil {
			t.logs.Error("task", "%v", err)
		}
	}
}

func viewNames(views []model.View) string {
	if len(views) == 0 {
		return ""
	}
	result := views[0].Name
	for _, view := range views[1:] {
		result += ", " + view.Name
	}
	return result
}
