// Package web 使用 go:embed 内嵌前端静态资源（HTML/CSS/JS），
// 无任何外部 CDN 依赖，离线可运行。
package web

import "embed"

// Files 内嵌 web/ 目录全部静态资源。
//
//go:embed index.html app.js style.css api.js enums.js components hooks pages
var Files embed.FS
