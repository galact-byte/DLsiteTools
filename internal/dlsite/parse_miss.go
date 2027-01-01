package dlsite

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	"DLsiteTools/internal/settings"
)

func parseMissDir() string {
	return filepath.Join(settings.ConfigDir(), "parse-miss")
}

func noteParseMiss(source string, body []byte, fallback error) error {
	source = safeSampleName(source)
	dir := parseMissDir()
	if err := os.MkdirAll(dir, 0o755); err == nil && len(body) > 0 {
		sample := body
		if len(sample) > 64<<10 {
			sample = sample[:64<<10]
		}
		name := source + "-" + time.Now().UTC().Format("20060102-150405") + ".html"
		_ = os.WriteFile(filepath.Join(dir, name), sample, 0o600)
		trimParseSamples(dir, 8)
	}
	msg := source + " 页面解析失败，站点可能已改版。已在本机保留样本，可稍后重试"
	if fallback != nil {
		return fmt.Errorf("%s: %w", msg, fallback)
	}
	return errors.New(msg)
}

func safeSampleName(source string) string {
	source = strings.TrimSpace(source)
	if source == "" {
		return "page"
	}
	var b strings.Builder
	for _, r := range source {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "page"
	}
	return b.String()
}

func trimParseSamples(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil || keep < 1 {
		return
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		names = append(names, e.Name())
	}
	if len(names) <= keep {
		return
	}
	sort.Strings(names)
	for _, name := range names[:len(names)-keep] {
		_ = os.Remove(filepath.Join(dir, name))
	}
}
