package emby

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/wushuo894/emby-pinyin/internal/logging"
	"github.com/wushuo894/emby-pinyin/internal/model"
	"github.com/wushuo894/emby-pinyin/internal/pinyin"
)

// ConfigProvider 让 Emby 客户端在配置修改后读取最新快照。
type ConfigProvider interface {
	Get() model.Config
}

// Client 封装 Emby HTTP API 和管理员账号缓存。
type Client struct {
	config  ConfigProvider
	logs    *logging.Store
	http    *http.Client
	adminMu sync.RWMutex
	adminID string
}

// NewClient 创建带超时的 Emby API 客户端。
func NewClient(config ConfigProvider, logs *logging.Store) *Client {
	return &Client{
		config: config,
		logs:   logs,
		http:   &http.Client{Timeout: 30 * time.Second},
	}
}

// ResetAdmin 在 Host 或 Key 修改后清除旧的管理员缓存。
func (c *Client) ResetAdmin() {
	c.adminMu.Lock()
	c.adminID = ""
	c.adminMu.Unlock()
}

// GetAdmin 查找第一个管理员用户并缓存其 ID。
func (c *Client) GetAdmin(ctx context.Context) (string, error) {
	c.adminMu.RLock()
	if c.adminID != "" {
		id := c.adminID
		c.adminMu.RUnlock()
		return id, nil
	}
	c.adminMu.RUnlock()
	cfg := c.config.Get()
	if cfg.Host == "" || cfg.Key == "" {
		return "", errors.New("请先在设置中填写 Emby Host 和 API Key")
	}
	var users []struct {
		ID     string `json:"Id"`
		Policy struct {
			IsAdministrator bool `json:"IsAdministrator"`
		} `json:"Policy"`
	}
	if err := c.getJSON(ctx, "/Users", cfg, &users); err != nil {
		return "", fmt.Errorf("获取 Emby 用户失败: %w", err)
	}
	for _, user := range users {
		if user.Policy.IsAdministrator && user.ID != "" {
			c.adminMu.Lock()
			c.adminID = user.ID
			c.adminMu.Unlock()
			c.logs.Info("emby", "adminUserId => %s", user.ID)
			return user.ID, nil
		}
	}
	return "", errors.New("未找到管理员账户，请检查 API Key")
}

// GetViews 获取媒体库并标记已启用的定时任务。
func (c *Client) GetViews(ctx context.Context) ([]model.View, error) {
	cfg := c.config.Get()
	if cfg.Host == "" || cfg.Key == "" {
		return []model.View{}, nil
	}
	admin, err := c.GetAdmin(ctx)
	if err != nil {
		return nil, err
	}
	var response struct {
		Items []struct {
			ID   string `json:"Id"`
			Name string `json:"Name"`
		} `json:"Items"`
	}
	if err := c.getJSON(ctx, "/Users/"+url.PathEscape(admin)+"/Views", cfg, &response); err != nil {
		return nil, fmt.Errorf("获取媒体库失败: %w", err)
	}
	cronIDs := make(map[string]struct{}, len(cfg.CronIDs))
	for _, id := range cfg.CronIDs {
		cronIDs[id] = struct{}{}
	}
	views := make([]model.View, 0, len(response.Items))
	for _, item := range response.Items {
		_, cronEnabled := cronIDs[item.ID]
		views = append(views, model.View{ID: item.ID, Name: item.Name, Cron: cronEnabled})
	}
	return views, nil
}

// GetItems 递归获取媒体库下所有可排序项目。
func (c *Client) GetItems(ctx context.Context, viewID string) ([]map[string]any, error) {
	admin, err := c.GetAdmin(ctx)
	if err != nil {
		return nil, err
	}
	cfg := c.config.Get()
	var response struct {
		Items []map[string]any `json:"Items"`
	}
	endpoint := "/Users/" + url.PathEscape(admin) + "/Items?ParentId=" + url.QueryEscape(viewID)
	if err := c.getJSON(ctx, endpoint, cfg, &response); err != nil {
		return nil, fmt.Errorf("获取媒体库项目失败: %w", err)
	}
	items := make([]map[string]any, 0, len(response.Items))
	for _, item := range response.Items {
		id, _ := item["Id"].(string)
		typeName, _ := item["Type"].(string)
		switch typeName {
		case "Folder", "CollectionFolder":
			nested, nestedErr := c.GetItems(ctx, id)
			if nestedErr != nil {
				return nil, nestedErr
			}
			items = append(items, nested...)
		case "Series", "Movie", "BoxSet", "Audio", "MusicAlbum", "MusicArtist", "Video", "Photo":
			items = append(items, item)
		}
	}
	return items, nil
}

// PinyinItem 更新单个项目的 SortName 和 LockedFields。
func (c *Client) PinyinItem(ctx context.Context, item map[string]any) (bool, error) {
	admin, err := c.GetAdmin(ctx)
	if err != nil {
		return false, err
	}
	cfg := c.config.Get()
	id, _ := item["Id"].(string)
	if seriesName, exists := item["SeriesName"]; exists && seriesName != nil {
		if seriesID, ok := item["SeriesId"].(string); ok && seriesID != "" {
			id = seriesID
		}
	}
	if id == "" {
		return false, errors.New("Emby 项目缺少 Id")
	}
	var detail map[string]any
	endpoint := "/Users/" + url.PathEscape(admin) + "/Items/" + url.PathEscape(id)
	if err := c.getJSON(ctx, endpoint, cfg, &detail); err != nil {
		return false, fmt.Errorf("读取项目 %s 失败: %w", id, err)
	}
	name, _ := detail["Name"].(string)
	sortName, _ := detail["SortName"].(string)
	if strings.HasSuffix(strings.ToLower(strings.TrimSpace(sortName)), "#lock") {
		c.logs.Debug("emby", "skip (locked): %s", sortName)
		return true, nil
	}
	newSortName := pinyin.SortName(name, cfg.PinyinMode)
	if newSortName == "" {
		return true, nil
	}
	detail["SortName"] = newSortName
	detail["ForcedSortName"] = newSortName
	detail["LockedFields"] = []string{"SortName"}
	if err := c.postJSON(ctx, "/Items/"+url.PathEscape(id), cfg, detail); err != nil {
		return false, fmt.Errorf("更新项目 %s 失败: %w", id, err)
	}
	c.logs.Debug("emby", "name: %s, sortName: %s", name, newSortName)
	return true, nil
}

// PinyinWebhook 将 Emby webhook 的 Item 交给同一套排序逻辑。
func (c *Client) PinyinWebhook(ctx context.Context, item map[string]any) error {
	_, err := c.PinyinItem(ctx, item)
	return err
}

func (c *Client) getJSON(ctx context.Context, endpoint string, cfg model.Config, target any) error {
	return c.requestJSON(ctx, http.MethodGet, endpoint, cfg, nil, target)
}

func (c *Client) postJSON(ctx context.Context, endpoint string, cfg model.Config, body any) error {
	return c.requestJSON(ctx, http.MethodPost, endpoint, cfg, body, nil)
}

// requestJSON 统一处理认证参数、状态码和 JSON 解码。
func (c *Client) requestJSON(ctx context.Context, method, endpoint string, cfg model.Config, body any, target any) error {
	base := strings.TrimRight(cfg.Host, "/")
	requestURL, err := url.Parse(base + endpoint)
	if err != nil {
		return err
	}
	query := requestURL.Query()
	query.Set("api_key", cfg.Key)
	requestURL.RawQuery = query.Encode()
	var reader io.Reader
	if body != nil {
		data, marshalErr := json.Marshal(body)
		if marshalErr != nil {
			return marshalErr
		}
		reader = strings.NewReader(string(data))
	}
	req, err := http.NewRequestWithContext(ctx, method, requestURL.String(), reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("Emby 返回 HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	if target == nil || len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("解析 Emby 响应失败: %w", err)
	}
	return nil
}
