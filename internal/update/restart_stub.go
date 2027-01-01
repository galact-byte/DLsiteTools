//go:build !windows

package update

import "fmt"

func restart(exe string) error {
	return fmt.Errorf("当前系统不支持自动替换程序")
}
