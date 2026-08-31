//go:build ios

package main

import (
	"C"
)

// 对于 iOS 构建，我们导出一个可供 WailsAppDelegate 调用的函数。
// 此包装函数可确保用户的 main.go 无需修改。

// WailsIOSMain 运行用户的 main()（application.New / app.Run）。该函数由
// WailsAppDelegate 在 didFinishLaunchingWithOptions 中调用，也就是说，仅在
// UIKit 启动之后才在后台线程上调用，从而避免 Go 运行时与 UIApplicationMain
// 同时启动（这种竞争条件偶尔会破坏真机上的 FrontBoard 启动握手，导致冷启动白屏或
// 触发场景创建看门狗 0x8BADF00D）。将所有应用设置移出操作系统主线程，
// 也能确保主线程上的 UIApplicationMain 不受阻塞。
//
//export WailsIOSMain
func WailsIOSMain() {
	main()
}
