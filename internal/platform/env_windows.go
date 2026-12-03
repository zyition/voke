//go:build windows

// env_windows.go：启动子进程前刷新本进程的环境块。
//
// why：voke 是常驻进程，进程启动后再装 / 改用户或系统环境变量（安装器写注册表并
// 广播 WM_SETTINGCHANGE）不会回灌到已运行进程。apps 走 mygo Shell.LaunchApp →
// ShellExecuteW，provider 走 os/exec，二者在没有显式环境块时都让子进程继承
// **voke 自身**的环境块，于是从 voke 启动的应用会一直看到启动 voke 那一刻的 PATH。
//
// 做法：以当前用户令牌调用 CreateEnvironmentBlock 重建「系统变量 + 用户变量」的
// 权威环境块（Windows 自己负责展开 %VAR% 与「系统 PATH 在前、用户 PATH 在后」），
// 再把差异覆盖回本进程。之后 ShellExecuteW / CreateProcess 创建的子进程自然继承
// 新值；不需要改 mygo，也不需要绕过 Shell 改走 CreateProcess（那会丢 AUMID / .lnk
// / 文件关联等 Shell 语义）。
//
// 线程：只改写 os 环境，不碰窗口 / 主循环；加锁串行化刷新，避免两个启动同时
// 逐条改写环境。单次实测约 2ms，调用点都在「用户按下启动」之后、真正创建进程
// 之前。

package platform

import (
	"log"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// envRefreshMu 串行化环境刷新（os.Setenv 逐条生效，不是原子替换整个环境块）。
var envRefreshMu sync.Mutex

// refreshProcessEnv 从注册表重建当前用户的环境块并覆盖到本进程。
// 失败只记一次日志并放行：子进程退回继承旧环境，不影响启动本身。
func refreshProcessEnv() {
	envRefreshMu.Lock()
	defer envRefreshMu.Unlock()

	var tok windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY|windows.TOKEN_DUPLICATE, &tok); err != nil {
		warnBenignSkipOnce("env:token", "voke 读取用户环境失败（令牌不可用）：%v", err)
		return
	}
	defer tok.Close()

	var block *uint16
	// bInherit=false：只要用户环境本身（系统变量 + HKCU\Environment），不要混入
	// 本进程可能已经过期的值。未出现在块里的进程私有变量保持原样（不删除）。
	if err := windows.CreateEnvironmentBlock(&block, tok, false); err != nil {
		warnBenignSkipOnce("env:block", "voke 读取用户环境失败：%v", err)
		return
	}
	defer windows.DestroyEnvironmentBlock(block)

	entries := make([]string, 0, 64)
	for p := block; *p != 0; {
		// 先扫到本条的 UTF-16 NUL 再推进指针：PATH 值里可能有非 ASCII 目录
		// （如「微信web开发者工具」），不能用解码后 UTF-8 字符串的字节长度算偏移。
		n := 0
		for q := p; *q != 0; q = (*uint16)(unsafe.Add(unsafe.Pointer(q), 2)) {
			n++
		}
		entries = append(entries, windows.UTF16ToString(unsafe.Slice(p, n)))
		p = (*uint16)(unsafe.Add(unsafe.Pointer(p), uintptr(n+1)*2))
	}

	// 首次刷新之后常规启动通常 changed=0，不会刷日志；只有确实改了环境
	// （安装器写 PATH 等）才落一行，便于对照「不重启 voke 也生效」。
	if changed := applyEnvironment(entries); changed > 0 {
		log.Printf("voke：已刷新子进程环境 %d 项", changed)
	}
}
