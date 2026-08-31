//go:build ios

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// modifyOptionsForIOS 调整适用于 iOS 的应用程序选项
func modifyOptionsForIOS(opts *application.Options) {
	// 在 iOS 上禁用信号处理程序以防止崩溃
	opts.DisableDefaultSignalHandler = true
}
