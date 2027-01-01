package dlsite

import (
	"context"
	"sync"
	"time"
)

const browseKindGap = 1200 * time.Millisecond

var (
	browseLifeMu   sync.Mutex
	browseLife     context.Context
	browseStop     context.CancelFunc
	browsePaceMu   sync.Mutex
	browsePaceNext = map[string]time.Time{}
	browseRevive   bool
)

func browseContext() context.Context {
	browseLifeMu.Lock()
	defer browseLifeMu.Unlock()
	if browseLife == nil || (browseLife.Err() != nil && browseRevive) {
		browseLife, browseStop = context.WithCancel(context.Background())
		browseRevive = false
	}
	if browseLife == nil {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		return ctx
	}
	return browseLife
}

// ArmBrowse 开始一次新的浏览请求。取消之后，只有这里会换上新的 context。
func ArmBrowse() {
	browseLifeMu.Lock()
	defer browseLifeMu.Unlock()
	browseRevive = true
	if browseLife == nil || browseLife.Err() != nil {
		browseLife, browseStop = context.WithCancel(context.Background())
		browseRevive = false
	}
}

// CancelBrowse 结束进行中的 DLsite 请求。
// 同一个请求里后面的步骤不会再拿到新的 context。
func CancelBrowse() {
	browseLifeMu.Lock()
	browseRevive = false
	stop := browseStop
	browseLifeMu.Unlock()
	if stop != nil {
		stop()
	}
}

func waitBrowseKind(kind string) {
	browsePaceMu.Lock()
	now := time.Now()
	ready := browsePaceNext[kind]
	if ready.IsZero() || ready.Before(now) {
		ready = now
	}
	browsePaceNext[kind] = ready.Add(browseKindGap)
	browsePaceMu.Unlock()
	if wait := time.Until(ready); wait > 0 {
		_ = sleepCtx(browseContext(), wait)
	}
}
