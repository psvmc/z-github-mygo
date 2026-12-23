//go:build windows

package util

import "golang.org/x/sys/windows"

// InitConsole 将 Windows 控制台切换为 UTF-8 代码页并启用虚拟终端，
// 使日志中的中文不会出现乱码；不依赖 cgo。
func InitConsole() {
	const cpUTF8 = 65001
	_ = windows.SetConsoleCP(cpUTF8)
	_ = windows.SetConsoleOutputCP(cpUTF8)
	for _, std := range []uint32{
		windows.STD_INPUT_HANDLE,
		windows.STD_OUTPUT_HANDLE,
		windows.STD_ERROR_HANDLE,
	} {
		handle, err := windows.GetStdHandle(std)
		if err != nil {
			continue
		}
		var mode uint32
		if err := windows.GetConsoleMode(handle, &mode); err != nil {
			continue
		}
		_ = windows.SetConsoleMode(handle, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
	}
}
