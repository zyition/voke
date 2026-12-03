//go:build windows

package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// preservePath 让测试对 PATH 的破坏在结束时复原（含“原本不存在”的情况）。
func preservePath(t *testing.T) {
	t.Helper()
	orig, had := os.LookupEnv("PATH")
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("PATH", orig)
		} else {
			_ = os.Unsetenv("PATH")
		}
	})
}

// TestRefreshProcessEnvRestoresCanonicalPath：第一次刷新拿到当前用户权威 PATH；
// 人为塞入旧条目后再刷新，必须逐字回到权威值（覆盖注册表读取 + UTF-16 解析 +
// applyEnvironment 整条链路）。PATH 里含中文字符时同时验证指针推进。
func TestRefreshProcessEnvRestoresCanonicalPath(t *testing.T) {
	preservePath(t)

	refreshProcessEnv()
	want := os.Getenv("PATH")
	if want == "" {
		t.Fatal("刷新后 PATH 为空")
	}
	if strings.Contains(want, "%") {
		t.Fatalf("权威 PATH 含未展开变量：%s", want)
	}

	const stale = `C:\__voke_stale__`
	if err := os.Setenv("PATH", stale+";"+want); err != nil {
		t.Fatal(err)
	}
	refreshProcessEnv()
	if got := os.Getenv("PATH"); got != want {
		t.Fatalf("刷新后未恢复权威 PATH\n got=%s\nwant=%s", got, want)
	}
}

// TestLaunchInheritsRefreshedPath：Launch 在 exec.Command 前刷新，子进程应继承
// 权威 PATH，而不是父进程被改坏的旧值。cmd.exe 的解析本身也走刷新后的 PATH。
func TestLaunchInheritsRefreshedPath(t *testing.T) {
	preservePath(t)

	refreshProcessEnv()
	want := os.Getenv("PATH")
	if want == "" {
		t.Fatal("刷新后 PATH 为空")
	}
	const stale = `C:\__voke_stale__`
	if err := os.Setenv("PATH", stale+";"+want); err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(t.TempDir(), "path.txt")
	// cmd.exe 不按 CommandLineToArgvW 解析参数，Go 给含空格的参数补的引号会被它
	// 当成重定向文件名的一部分。临时目录含空格时跳过（真机上用户名可能带空格）。
	if strings.ContainsAny(out, " \t") {
		t.Skipf("cmd.exe 重定向无法安全引用含空格的路径：%s", out)
	}
	if err := Launch("cmd.exe", []string{"/c", "echo %PATH%>" + out}, true); err != nil {
		t.Fatalf("Launch: %v", err)
	}

	var data []byte
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if b, err := os.ReadFile(out); err == nil && len(b) > 0 {
			data = b
			break
		}
	}
	if len(data) == 0 {
		t.Fatal("子进程没有写出 PATH")
	}
	got := strings.TrimSpace(strings.ReplaceAll(string(data), "\r\n", "\n"))
	if strings.Contains(got, stale) {
		t.Fatalf("子进程仍继承旧 PATH：%s", got)
	}
	if got != want {
		t.Fatalf("子进程 PATH 不是权威值\n got=%s\nwant=%s", got, want)
	}
}
