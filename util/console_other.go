//go:build !windows

package util

// InitConsole 在非 Windows 平台上无需切换代码页，终端默认使用 UTF-8。
func InitConsole() {}
