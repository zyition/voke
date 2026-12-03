package platform

import (
	"os"
	"strings"
)

// applyEnvironment 把 "NAME=VALUE" 形式的条目覆盖到本进程环境，返回实际改动条数。
// 只覆盖、不删除：环境块里没有的进程私有变量保持原样。空名与 "=C:" 这类驱动器
// 当前目录变量跳过；值相同不计改动（Windows 上变量名大小写不敏感由
// GetEnvironmentVariableW / SetEnvironmentVariableW 保证）。
//
// 独立成跨平台函数是为了 Linux 单测能直接覆盖“覆盖 / 跳过 / 计数”逻辑；
// 读取注册表、UTF-16 环境块与 Shell 继承仍是 Windows 专属，见 env_windows.go
// 与其同名测试。
func applyEnvironment(entries []string) int {
	changed := 0
	for _, entry := range entries {
		name, value, ok := strings.Cut(entry, "=")
		if !ok || name == "" {
			continue
		}
		if os.Getenv(name) == value {
			continue
		}
		if err := os.Setenv(name, value); err != nil {
			warnBenignSkipOnce("env:set:"+name, "voke 更新环境变量 %s 失败：%v", name, err)
			continue
		}
		changed++
	}
	return changed
}
