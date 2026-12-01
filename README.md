# Emby Pinyin

Emby Pinyin 为 Emby 媒体库生成中文拼音排序字段，并支持锁定规则、定时任务和 webhook 自动处理。

项目已经重构为 Vue 3 + Vuetify 前端和 Go 后端。Go 服务同时提供 API 与前端静态文件，默认监听 `9198` 端口。

## 界面预览

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./images/screenshot-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="./images/screenshot.png">
  <img alt="Emby Pinyin 界面预览" src="./images/screenshot-dark.png">
</picture>

## 支持的排序模式

| 模式 | 示例 |
| --- | --- |
| 全拼 | `chu men de shi jie` |
| 首字母 | `c m d s j` |
| 前置字母 | `c_楚门的世界` |
| 默认 | 保持原名 |

排序标题以 `#lock` 结尾的项目会跳过自动修改，大小写和尾部空格均兼容。

## 本地开发

```bash
# 启动前端开发服务器，/api 会代理到 9198
cd emby-pinyin-ui
pnpm install
pnpm dev

# 启动 Go 服务
go run ./cmd/emby-pinyin
```

生产构建可以执行 `./package.sh`。构建后的 Go 服务默认从 `emby-pinyin-ui/dist` 读取页面，也可以通过 `WEB_ROOT` 指定静态资源目录。

## Docker

```bash
docker build -f docker/Dockerfile -t emby-pinyin .
docker run -d \
  --name emby-pinyin \
  -v /volume1/docker/emby-pinyin/config:/config \
  -p 9198:9198 \
  -e PORT=9198 \
  -e CONFIG=/config \
  -e TZ=Asia/Shanghai \
  --restart always \
  emby-pinyin
```

## 环境变量

| 变量 | 作用 | 默认值 |
| --- | --- | --- |
| `PORT` | HTTP 服务端口 | `9198` |
| `CONFIG` | 配置目录 | `config` |
| `WEB_ROOT` | 前端静态文件目录 | `emby-pinyin-ui/dist` |
| `TZ` | 容器时区 | `Asia/Shanghai` |

在页面设置中填写 Emby Host 和 API Key 后，选择媒体库即可开始排序。Webhook 地址为 `http://服务器地址:9198/api/web_hook`，请求体使用 Emby 默认 JSON 格式。
