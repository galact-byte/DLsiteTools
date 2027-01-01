package fileutil

import "os"

// Quarantine 把读失败的原文留成 path.corrupt，避免下次保存时再也看不出原来是什么。
func Quarantine(path string, data []byte) {
	if path == "" || len(data) == 0 {
		return
	}
	_ = os.WriteFile(path+".corrupt", data, 0o600)
}
