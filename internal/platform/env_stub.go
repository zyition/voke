//go:build !windows

package platform

// refreshProcessEnv 非 Windows 占位：只有 Windows 的 ShellExecuteW / CreateProcess
// 子进程继承进程环境块，其余平台保持启动行为不变。
func refreshProcessEnv() {}
