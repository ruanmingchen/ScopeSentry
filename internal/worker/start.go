// worker-------------------------------------
// @file      : start.go
// @author    : Autumn
// @contact   : rainy-autumn@outlook.com
// @time      : 2025/11/2 17:57
// -------------------------------------------

package worker

import (
	"context"
	"time"
)

// workerCancel 持有后台 worker 的取消函数, 避免 context 泄漏;进程退出时可调用 StopWorkers。
var workerCancel context.CancelFunc

func Run() {
	var ctx context.Context
	ctx, workerCancel = context.WithCancel(context.Background())
	go IconHandle(ctx)
	go ScreenshotHandle(ctx)
	go IPAssetHandle(ctx)
	time.Sleep(3 * time.Second)
}

// StopWorkers 取消后台 worker 的 context, 触发优雅退出。
func StopWorkers() {
	if workerCancel != nil {
		workerCancel()
	}
}
