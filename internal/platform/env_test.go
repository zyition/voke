package platform

import (
	"os"
	"testing"
)

// TestApplyEnvironment 覆盖跨平台的应用逻辑：覆盖已有值、相同值不计、空值、
// 重复项后者胜、空名 / 无等号 / "=C:" 隐藏变量跳过、Setenv 失败不中断。
// Windows 的变量名大小写不敏感由系统 API 保证，本测试在 Linux 上按区分大小写跑。
func TestApplyEnvironment(t *testing.T) {
	t.Setenv("VOKE_UT_CHANGE", "old")
	t.Setenv("VOKE_UT_SAME", "same")
	t.Setenv("VOKE_UT_EMPTY", "old")
	t.Setenv("VOKE_UT_DUP", "0")
	t.Setenv("VOKE_UT_NEW", "")

	entries := []string{
		"VOKE_UT_CHANGE=new",
		"VOKE_UT_SAME=same",
		"VOKE_UT_EMPTY=",
		"VOKE_UT_DUP=1",
		"VOKE_UT_DUP=2",
		"VOKE_UT_NEW=created",
		"NO_EQUALS",
		"=C:=C:\\work",
		"=empty-name",
		"VOKE_UT_NUL=a\x00b", // Setenv 拒绝 NUL，应跳过且不影响后续
	}
	if got := applyEnvironment(entries); got != 5 {
		t.Fatalf("改动计数应为 5（change/empty/dup×2/new），实得 %d", got)
	}

	for _, tc := range []struct{ key, want string }{
		{"VOKE_UT_CHANGE", "new"},
		{"VOKE_UT_SAME", "same"},
		{"VOKE_UT_EMPTY", ""},
		{"VOKE_UT_DUP", "2"},
		{"VOKE_UT_NEW", "created"},
		{"VOKE_UT_NUL", ""},
	} {
		if got := os.Getenv(tc.key); got != tc.want {
			t.Errorf("%s = %q，期望 %q", tc.key, got, tc.want)
		}
	}

	// 再应用一次不含重复项的内容：全部已一致，计数必须是 0（避免每次启动都刷
	// “已刷新”日志）。重复项本身不幂等（1 → 2 每轮都变），单独排除。
	idempotent := []string{
		"VOKE_UT_CHANGE=new",
		"VOKE_UT_SAME=same",
		"VOKE_UT_EMPTY=",
		"VOKE_UT_DUP=2",
		"VOKE_UT_NEW=created",
		"NO_EQUALS",
		"=C:=C:\\work",
	}
	if got := applyEnvironment(idempotent); got != 0 {
		t.Errorf("幂等应用应计 0 项，实得 %d", got)
	}
}
