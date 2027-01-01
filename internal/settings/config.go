package settings

import (
	"os"
	"path/filepath"
	"sync"
)

var (
	mu          sync.Mutex
	overrideDir string
)

func defaultConfigDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base, _ = os.UserHomeDir()
	}
	return filepath.Join(base, "DLsiteTools")
}

// ConfigDir 返回 DLsiteTools 的配置根目录。Windows 上为 %AppData%\DLsiteTools。
// 首次使用时若目录不存在会创建。
func ConfigDir() string {
	mu.Lock()
	dir := overrideDir
	mu.Unlock()
	if dir == "" {
		dir = defaultConfigDir()
	}
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// RedirectConfigDir 把配置目录指到测试目录。返回的函数会改回去。
func RedirectConfigDir(dir string) func() {
	mu.Lock()
	old := overrideDir
	overrideDir = dir
	mu.Unlock()
	return func() {
		mu.Lock()
		overrideDir = old
		mu.Unlock()
	}
}
