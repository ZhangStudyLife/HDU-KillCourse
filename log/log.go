package log

import (
	"sync"
	"time"
)

var mu sync.Mutex
var lines []string

func Info(msg string) {
	mu.Lock()
	defer mu.Unlock()
	if len(msg) > 256 {
		msg = "任务状态更新"
	}
	if len(lines) >= 80 {
		lines = lines[1:]
	}
	lines = append(lines, time.Now().Format("15:04:05")+"  "+msg)
}
func Error(msg string) { Info("错误 · " + msg) }
func Lines() []string {
	mu.Lock()
	defer mu.Unlock()
	return append([]string{}, lines...)
}
