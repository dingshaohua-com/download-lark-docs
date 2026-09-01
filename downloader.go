package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type CLI interface {
	Run(context.Context, ...string) ([]byte, error)
}

type workingDirCLI interface {
	RunInDir(context.Context, string, ...string) ([]byte, error)
}

type Node struct {
	SpaceID     string `json:"space_id"`
	Token       string `json:"node_token"`
	ParentToken string `json:"parent_node_token"`
	Title       string `json:"title"`
	Type        string `json:"obj_type"`
	HasChild    bool   `json:"has_child"`
	Path        string `json:"-"`
}

type DownloadOptions struct {
	URL         string `json:"url"`
	OutputDir   string `json:"outputDir"`
	Concurrency int    `json:"concurrency"`
	Retries     int    `json:"retries"`
	Resume      bool   `json:"resume"`
	Profile     string `json:"profile"`
}

type ManifestItem struct {
	Token     string `json:"token"`
	Title     string `json:"title"`
	Type      string `json:"type"`
	File      string `json:"file"`
	AssetsDir string `json:"assets_dir"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
}

type Manifest struct {
	SourceURL  string         `json:"source_url"`
	StartedAt  time.Time      `json:"started_at"`
	FinishedAt time.Time      `json:"finished_at"`
	Items      []ManifestItem `json:"items"`
}

type DownloadResult struct {
	Total        int    `json:"total"`
	Success      int    `json:"success"`
	Failed       int    `json:"failed"`
	Skipped      int    `json:"skipped"`
	ManifestPath string `json:"manifestPath"`
}

type Progress struct {
	Completed int    `json:"completed"`
	Total     int    `json:"total"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	Message   string `json:"message"`
}

type Downloader struct {
	CLI      CLI
	Sleep    func(context.Context, time.Duration) error
	Progress func(Progress)
}

func NewDownloader(cli CLI) *Downloader {
	return &Downloader{CLI: cli, Sleep: sleepContext}
}

func parseWikiToken(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Host != "" && !strings.HasSuffix(u.Host, ".feishu.cn") && !strings.HasSuffix(u.Host, ".larkoffice.com")) {
		return "", errors.New("请输入有效的飞书 Wiki 链接")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 2 || parts[0] != "wiki" || parts[1] == "" {
		return "", errors.New("请输入形如 https://xxx.feishu.cn/wiki/<token> 的链接")
	}
	return parts[1], nil
}

var unsafeFilename = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]`)

func sanitizeFilename(name string) string {
	name = strings.TrimSpace(unsafeFilename.ReplaceAllString(name, "_"))
	name = strings.Trim(name, ". ")
	if name == "" {
		return "未命名文档"
	}
	if len([]rune(name)) > 100 {
		name = string([]rune(name)[:100])
	}
	return name
}

func parseNodeInfo(data []byte) (Node, error) {
	nodes, err := collectNodes(data)
	if err != nil || len(nodes) == 0 {
		return Node{}, fmt.Errorf("无法解析 Wiki 节点信息: %w", err)
	}
	return nodes[0], nil
}

func parseNodeList(data []byte) ([]Node, error) {
	return collectNodes(data)
}

func collectNodes(data []byte) ([]Node, error) {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	var nodes []Node
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if token, ok := stringValue(x, "node_token", "wiki_token"); ok {
				nodes = append(nodes, Node{
					SpaceID: valueString(x["space_id"]), Token: token,
					ParentToken: valueString(x["parent_node_token"]), Title: valueString(x["title"]),
					Type: valueString(x["obj_type"]), HasChild: valueBool(x["has_child"]),
				})
				return
			}
			for _, child := range x {
				walk(child)
			}
		case []any:
			for _, child := range x {
				walk(child)
			}
		}
	}
	walk(raw)
	if len(nodes) == 0 {
		return nil, errors.New("响应中没有节点")
	}
	return nodes, nil
}

func stringValue(m map[string]any, keys ...string) (string, bool) {
	for _, key := range keys {
		if s := valueString(m[key]); s != "" {
			return s, true
		}
	}
	return "", false
}

func valueString(v any) string { s, _ := v.(string); return s }
func valueBool(v any) bool     { b, _ := v.(bool); return b }

func (d *Downloader) Download(ctx context.Context, opts DownloadOptions) (DownloadResult, error) {
	if d == nil || d.CLI == nil {
		return DownloadResult{}, errors.New("下载器未初始化")
	}
	token, err := parseWikiToken(opts.URL)
	if err != nil {
		return DownloadResult{}, err
	}
	if strings.TrimSpace(opts.OutputDir) == "" {
		return DownloadResult{}, errors.New("请选择下载目录")
	}
	if opts.Concurrency <= 0 {
		return DownloadResult{}, errors.New("并发数必须大于 0")
	}
	if opts.Concurrency > 8 {
		opts.Concurrency = 8
	}
	if opts.Retries < 0 {
		opts.Retries = 0
	}
	started := time.Now()
	rootData, err := d.run(ctx, opts.Profile, "wiki", "+node-get", "--node-token", token, "--as", "user", "--format", "json")
	if err != nil {
		return DownloadResult{}, friendlyCLIError("读取根节点", err)
	}
	root, err := parseNodeInfo(rootData)
	if err != nil {
		return DownloadResult{}, err
	}
	root.Path = ""
	nodes := []Node{root}
	if root.HasChild {
		children, listErr := d.collectChildren(ctx, opts.Profile, root.SpaceID, root.Token, sanitizeFilename(root.Title))
		if listErr != nil {
			return DownloadResult{}, listErr
		}
		nodes = append(nodes, children...)
	}
	manifest := Manifest{SourceURL: opts.URL, StartedAt: started, Items: make([]ManifestItem, len(nodes))}
	jobs := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	completed := 0
	for worker := 0; worker < opts.Concurrency; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				item := d.downloadNode(ctx, opts, nodes[i])
				mu.Lock()
				manifest.Items[i] = item
				completed++
				current := completed
				mu.Unlock()
				if d.Progress != nil {
					d.Progress(Progress{Completed: current, Total: len(nodes), Title: item.Title, Status: item.Status, Message: item.Error})
				}
			}
		}()
	}
	for i := range nodes {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	manifest.FinishedAt = time.Now()
	manifestPath := filepath.Join(opts.OutputDir, "manifest.json")
	if err := writeJSON(manifestPath, manifest); err != nil {
		return DownloadResult{}, err
	}
	result := DownloadResult{Total: len(nodes), ManifestPath: manifestPath}
	for _, item := range manifest.Items {
		switch item.Status {
		case "success":
			result.Success++
		case "skipped":
			result.Skipped++
		default:
			result.Failed++
		}
	}
	return result, nil
}

func (d *Downloader) collectChildren(ctx context.Context, profile, spaceID, parent, parentPath string) ([]Node, error) {
	data, err := d.run(ctx, profile, "wiki", "+node-list", "--space-id", spaceID, "--parent-node-token", parent,
		"--page-size", "50", "--page-all", "--page-limit", "0", "--as", "user", "--format", "json")
	if err != nil {
		return nil, friendlyCLIError("读取目录", err)
	}
	children, err := parseNodeList(data)
	if err != nil {
		if strings.Contains(err.Error(), "没有节点") {
			return nil, nil
		}
		return nil, err
	}
	var all []Node
	for _, child := range children {
		child.SpaceID = spaceID
		child.Path = filepath.Join(parentPath, sanitizeFilename(child.Title))
		all = append(all, child)
		if child.HasChild {
			nested, nestedErr := d.collectChildren(ctx, profile, spaceID, child.Token, child.Path)
			if nestedErr != nil {
				return nil, nestedErr
			}
			all = append(all, nested...)
		}
	}
	return all, nil
}

func (d *Downloader) downloadNode(ctx context.Context, opts DownloadOptions, node Node) ManifestItem {
	rel := node.Path
	if rel == "" {
		rel = sanitizeFilename(node.Title)
	}
	file := filepath.Join(opts.OutputDir, rel+".md")
	assets := filepath.Join(opts.OutputDir, rel+".assets")
	item := ManifestItem{Token: node.Token, Title: node.Title, Type: node.Type, File: file, AssetsDir: assets}
	if opts.Resume {
		if info, err := os.Stat(file); err == nil && info.Size() > 0 {
			item.Status = "skipped"
			return item
		}
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		item.Status = "failed"
		item.Error = err.Error()
		return item
	}
	args := []string{"drive", "+export", "--token", node.Token, "--doc-type", "wiki", "--file-extension", "markdown",
		"--file-name", filepath.Base(file), "--output-dir", ".", "--overwrite", "--as", "user", "--format", "json"}
	var err error
	for attempt := 0; attempt <= opts.Retries; attempt++ {
		_, err = d.runInDir(ctx, filepath.Dir(file), opts.Profile, args...)
		if err == nil {
			item.Status = "success"
			return item
		}
		if attempt < opts.Retries {
			if sleepErr := d.Sleep(ctx, time.Duration(1<<attempt)*time.Second); sleepErr != nil {
				err = sleepErr
				break
			}
		}
	}
	item.Status = "failed"
	item.Error = friendlyCLIError("导出文档", err).Error()
	return item
}

func (d *Downloader) run(ctx context.Context, profile string, args ...string) ([]byte, error) {
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	return d.CLI.Run(ctx, args...)
}

func (d *Downloader) runInDir(ctx context.Context, dir, profile string, args ...string) ([]byte, error) {
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	if cli, ok := d.CLI.(workingDirCLI); ok {
		return cli.RunInDir(ctx, dir, args...)
	}
	return d.CLI.Run(ctx, args...)
}

func friendlyCLIError(stage string, err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "131005") || strings.Contains(strings.ToLower(msg), "not found") || strings.Contains(strings.ToLower(msg), "unauthorized") {
		return fmt.Errorf("%s失败：当前 User Token 无权访问该文档，请先执行 lark-cli auth login --domain all 后重试", stage)
	}
	return fmt.Errorf("%s失败：%s", stage, msg)
}

func writeJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func sortNodes(nodes []Node) {
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Path < nodes[j].Path })
}
