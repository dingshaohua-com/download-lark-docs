# 飞书文档下载器

基于 Go、Wails 3 和 Vue 3 的桌面 App，用于并发导出整个飞书 Wiki 子目录。

## 功能

- 默认 4 并发，最高 8 并发
- 递归保留 Wiki 目录结构
- 每篇文档使用独立 `.assets` 目录
- 下载图片并展开 `docx` / `sheet` 文档
- 失败指数退避重试
- 断点续传：跳过已有非空 Markdown
- 生成 `manifest.json`，记录成功、失败和跳过项
- 支持停止正在运行的任务

## 前置条件

确保 `lark-cli` 在 `PATH` 中，并完成用户授权：

```bash
lark-cli auth login --domain all
lark-cli auth status --verify -o json
```

## 开发与构建

```bash
# 开发模式
wails3 dev

# 测试与覆盖率
go test -coverprofile=coverage.out .
go tool cover -func=coverage.out

# 构建前端及 macOS 二进制
cd frontend && pnpm build
cd .. && go build -tags production -trimpath -buildvcs=false -ldflags="-w -s" -o bin/feishu-doc-downloader
```

启动 App 后，填写飞书 Wiki 链接、选择本地保存目录并点击“开始下载”。App 只在执行下载时访问飞书，不保存任何 Token 或密钥。
