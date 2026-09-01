package main

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"sync"

	"github.com/adrg/xdg"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type ExecCLI struct{ Path string }

func (e ExecCLI) Run(ctx context.Context, args ...string) ([]byte, error) {
	return e.run(ctx, "", args...)
}

func (e ExecCLI) RunInDir(ctx context.Context, dir string, args ...string) ([]byte, error) {
	return e.run(ctx, dir, args...)
}

func (e ExecCLI) run(ctx context.Context, dir string, args ...string) ([]byte, error) {
	path := e.Path
	if path == "" {
		path = "lark-cli"
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return nil, errors.New(strings.TrimSpace(stderr.String()))
		}
		return nil, err
	}
	return stdout.Bytes(), nil
}

type AppService struct {
	mu     sync.Mutex
	cancel context.CancelFunc
}

func (s *AppService) DefaultDownloadDirectory() string {
	return xdg.UserDirs.Download
}

func (s *AppService) SelectOutputDirectory() (string, error) {
	return application.Get().Dialog.OpenFile().CanChooseDirectories(true).CanChooseFiles(false).
		CanCreateDirectories(true).SetTitle("选择飞书文档下载目录").PromptForSingleSelection()
}

func (s *AppService) CheckEnvironment() error {
	if _, err := exec.LookPath("lark-cli"); err != nil {
		return errors.New("未找到 lark-cli，请先安装并完成授权")
	}
	return nil
}

func (s *AppService) StartDownload(options DownloadOptions) (DownloadResult, error) {
	if err := s.CheckEnvironment(); err != nil {
		return DownloadResult{}, err
	}
	s.mu.Lock()
	if s.cancel != nil {
		s.mu.Unlock()
		return DownloadResult{}, errors.New("已有下载任务正在运行")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.cancel = nil; s.mu.Unlock() }()
	d := NewDownloader(ExecCLI{})
	d.Progress = func(progress Progress) { application.Get().Event.Emit("download:progress", progress) }
	return d.Download(ctx, options)
}

func (s *AppService) CancelDownload() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel == nil {
		return false
	}
	s.cancel()
	return true
}
