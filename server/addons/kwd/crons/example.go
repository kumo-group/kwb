package crons

import (
	"context"

	cronlib "xygo/internal/library/cron"
)

func init() {
	cronlib.Register(&ExampleTask{})
}

// ExampleTask 示例定时任务
// 注册后需在后台 系统管理→定时任务 中添加任务并配置 cron 表达式
type ExampleTask struct{}

func (t *ExampleTask) GetName() string {
	return "kwd.example"
}

func (t *ExampleTask) Execute(ctx context.Context, params []string) (string, error) {
	return "example task executed", nil
}
