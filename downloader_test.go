package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeCLI struct {
	mu       sync.Mutex
	outputs  map[string]string
	failures map[string]int
	calls    []string
	running  int
	maxRun   int
}

func (f *fakeCLI) Run(_ context.Context, args ...string) ([]byte, error) {
	key := strings.Join(args, " ")
	f.mu.Lock()
	f.calls = append(f.calls, key)
	f.running++
	if f.running > f.maxRun {
		f.maxRun = f.running
	}
	if f.failures[key] > 0 {
		f.failures[key]--
		f.running--
		f.mu.Unlock()
		return nil, errors.New("code=99991400 rate limit")
	}
	out := f.outputs[key]
	f.mu.Unlock()
	time.Sleep(5 * time.Millisecond)
	f.mu.Lock()
	f.running--
	f.mu.Unlock()
	return []byte(out), nil
}

func TestParseWikiURL(t *testing.T) {
	token, err := parseWikiToken("https://example.feishu.cn/wiki/GopawQS1QiN0aEkurWQcq7Xpn2f?from=from_copylink")
	if err != nil || token != "GopawQS1QiN0aEkurWQcq7Xpn2f" {
		t.Fatalf("parseWikiToken() = %q, %v", token, err)
	}
	if _, err := parseWikiToken("https://example.com/doc/123"); err == nil {
		t.Fatal("非飞书 Wiki URL 应返回错误")
	}
}

func TestSanitizeFilename(t *testing.T) {
	got := sanitizeFilename(" 需求/PRD: v1? ")
	if got != "需求_PRD_ v1_" {
		t.Fatalf("sanitizeFilename() = %q", got)
	}
	if got := sanitizeFilename("..."); got != "未命名文档" {
		t.Fatalf("空文件名回退 = %q", got)
	}
}

func TestParseNodePayloads(t *testing.T) {
	info, err := parseNodeInfo([]byte(`{"data":{"node":{"space_id":"sp1","node_token":"root","title":"根目录","obj_type":"docx","has_child":true}}}`))
	if err != nil || info.SpaceID != "sp1" || info.Token != "root" || !info.HasChild {
		t.Fatalf("parseNodeInfo() = %#v, %v", info, err)
	}
	nodes, err := parseNodeList([]byte(`{"data":{"items":[{"node_token":"a","parent_node_token":"root","title":"A","obj_type":"docx","has_child":false}]}}`))
	if err != nil || len(nodes) != 1 || nodes[0].ParentToken != "root" {
		t.Fatalf("parseNodeList() = %#v, %v", nodes, err)
	}
}

func TestDownloaderRecursiveConcurrentResumeAndManifest(t *testing.T) {
	out := t.TempDir()
	cli := &fakeCLI{outputs: map[string]string{}, failures: map[string]int{}}
	cli.outputs["wiki +node-get --node-token root --as user --format json"] = `{"data":{"node":{"space_id":"sp1","node_token":"root","title":"根","obj_type":"docx","has_child":true}}}`
	cli.outputs["wiki +node-list --space-id sp1 --parent-node-token root --page-size 50 --page-all --page-limit 0 --as user --format json"] = `{"data":{"items":[{"node_token":"a","parent_node_token":"root","title":"文档A","obj_type":"docx","has_child":false},{"node_token":"b","parent_node_token":"root","title":"目录B","obj_type":"docx","has_child":true}]}}`
	cli.outputs["wiki +node-list --space-id sp1 --parent-node-token b --page-size 50 --page-all --page-limit 0 --as user --format json"] = `{"data":{"items":[{"node_token":"c","parent_node_token":"b","title":"表格C","obj_type":"sheet","has_child":false}]}}`
	for _, token := range []string{"root", "a", "b", "c"} {
		cli.outputs["drive +export --token "+token+" --doc-type wiki --file-extension markdown --file-name "+filepath.Base(map[string]string{"root": "根.md", "a": "根/文档A.md", "b": "根/目录B.md", "c": "根/目录B/表格C.md"}[token])+" --output-dir . --overwrite --as user --format json"] = "ok"
	}
	cli.failures["drive +export --token a --doc-type wiki --file-extension markdown --file-name 文档A.md --output-dir . --overwrite --as user --format json"] = 1

	d := NewDownloader(cli)
	d.Sleep = func(context.Context, time.Duration) error { return nil }
	result, err := d.Download(context.Background(), DownloadOptions{URL: "https://x.feishu.cn/wiki/root", OutputDir: out, Concurrency: 3, Retries: 2})
	if err != nil {
		t.Fatal(err)
	}
	if result.Success != 4 || result.Failed != 0 || cli.maxRun < 2 {
		t.Fatalf("result=%#v max concurrency=%d", result, cli.maxRun)
	}
	manifestData, err := os.ReadFile(filepath.Join(out, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest Manifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil || len(manifest.Items) != 4 {
		t.Fatalf("manifest=%#v err=%v", manifest, err)
	}

	if err := os.MkdirAll(filepath.Join(out, "根"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "根/文档A.md"), []byte("done"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err = d.Download(context.Background(), DownloadOptions{URL: "https://x.feishu.cn/wiki/root", OutputDir: out, Concurrency: 2, Retries: 0, Resume: true})
	if err != nil || result.Skipped != 1 {
		t.Fatalf("resume result=%#v err=%v", result, err)
	}
}

func TestDownloaderRejectsInvalidOptionsAndAuthFailure(t *testing.T) {
	d := NewDownloader(&fakeCLI{outputs: map[string]string{}, failures: map[string]int{}})
	if _, err := d.Download(context.Background(), DownloadOptions{}); err == nil {
		t.Fatal("空配置应失败")
	}
	failing := commandFunc(func(context.Context, ...string) ([]byte, error) {
		return nil, errors.New("code=131005, msg=not found")
	})
	d = NewDownloader(failing)
	_, err := d.Download(context.Background(), DownloadOptions{URL: "https://x.feishu.cn/wiki/root", OutputDir: t.TempDir(), Concurrency: 1})
	if err == nil || !strings.Contains(err.Error(), "User Token") {
		t.Fatalf("授权错误提示不明确: %v", err)
	}
}

type commandFunc func(context.Context, ...string) ([]byte, error)

func (f commandFunc) Run(ctx context.Context, args ...string) ([]byte, error) {
	return f(ctx, args...)
}

func TestHelpersAndAppService(t *testing.T) {
	nodes := []Node{{Path: "z"}, {Path: "a"}}
	sortNodes(nodes)
	if nodes[0].Path != "a" {
		t.Fatal("sortNodes 未排序")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sleepContext(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("sleepContext=%v", err)
	}

	cli := ExecCLI{Path: "/bin/echo"}
	out, err := cli.Run(context.Background(), "hello")
	if err != nil || strings.TrimSpace(string(out)) != "hello" {
		t.Fatalf("ExecCLI=%q, %v", out, err)
	}
	if _, err := (ExecCLI{Path: "/usr/bin/false"}).Run(context.Background()); err == nil {
		t.Fatal("失败命令应返回错误")
	}

	service := &AppService{}
	if service.DefaultDownloadDirectory() == "" {
		t.Fatal("系统默认下载目录不应为空")
	}
	if err := service.CheckEnvironment(); err != nil {
		t.Fatalf("lark-cli 应已安装: %v", err)
	}
	if service.CancelDownload() {
		t.Fatal("空闲时不应取消成功")
	}
	cancelled := false
	service.cancel = func() { cancelled = true }
	if !service.CancelDownload() || !cancelled {
		t.Fatal("运行任务应可取消")
	}
	service.cancel = nil
	if _, err := service.StartDownload(DownloadOptions{}); err == nil {
		t.Fatal("无效参数应失败")
	}
	if (&GreetService{}).Greet("Codex") != "Hello Codex!" {
		t.Fatal("旧服务行为异常")
	}
}
