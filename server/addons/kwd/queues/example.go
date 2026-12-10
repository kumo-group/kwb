package queues

import (
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/frame/g"
	"xygo/internal/library/queue"
)

// Topic 常量（生产者通过引用此常量投递消息）
const TopicExample = "kwd.example"

func init() {
	queue.Register(&ExampleConsumer{})
}

type ExampleConsumer struct{}

func (c *ExampleConsumer) GetTopic() string { return TopicExample }

func (c *ExampleConsumer) Handle(ctx context.Context, msg *queue.Message) error {
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(msg.Body), &data); err != nil {
		g.Log().Errorf(ctx, "[queue:%s] unmarshal failed: %v", TopicExample, err)
		return nil
	}
	g.Log().Infof(ctx, "[queue:%s] received: %v", TopicExample, data)
	return nil
}
