package web

import "embed"

// Files 保存发布二进制中的前端资源，构建脚本会在编译前同步最新 dist。
//
//go:embed public
var Files embed.FS
