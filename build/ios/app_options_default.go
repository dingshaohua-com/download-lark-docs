//go:build !ios

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// modifyOptionsForIOS 在非 iOS 平台上不执行任何操作
func modifyOptionsForIOS(opts *application.Options) {
	// 非 iOS 平台无需修改
}
