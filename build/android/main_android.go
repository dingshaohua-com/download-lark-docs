//go:build android

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func init() {
	// 注册 main 函数，以便在 Android 应用初始化时调用
	// 这是必需的，因为在 c-shared 构建模式下，main() 不会被自动调用
	application.RegisterAndroidMain(main)
}
