[English Version](./README.md)

# 前端 Demo 说明

`atelier.html` 是这个图片处理演示的纯静态前端，默认不依赖 Node 构建链、打包器或独立前端工程。

## 推荐的本地使用方式

日常开发和联调，优先直接启动内置 Go demo：

```bash
go run ./cmd/demo
```

然后访问：

```text
http://localhost:8080/atelier.html
```

这是推荐模式，因为静态页面和 `/api/process` 会保持同源，联调最简单。

## 前端静态部署

如果你需要把前端静态资源单独导出，可以执行：

```bash
./script/deploy_frontend.sh
```

也可以指定自定义输出目录：

```bash
./script/deploy_frontend.sh ./frontend/dist
```

脚本会把 `frontend/static/` 下的文件复制到目标目录。之后你只需要：

1. 用 Web 服务器或 CDN 托管导出的静态目录。
2. 保证 `/api/process` 和 `/api/healthz` 仍然转发到 Go 后端服务。

## 可选的前端单独调试

独立前端工程只是可选项，不是必需项。如果你只是想单独看页面布局或样式，也可以直接把静态目录跑起来：

```bash
python3 -m http.server 4173 -d frontend/static
```

说明：

- 这种方式只适合可选的 UI 调试。
- 真正的图片处理仍然依赖 `/api/process`。
- 想完整验证交互链路，仍然建议使用 `go run ./cmd/demo`。

## 相关文件

- `frontend/static/atelier.html`：工作台页面
- `frontend/static/atelier.css`：工作台样式
- `frontend/static/app.js`：交互逻辑、双语切换、预览、导出与引导
- `script/deploy_frontend.sh`：前端静态部署脚本
