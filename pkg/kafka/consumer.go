package kafka

import (
    "context"
    "encoding/json"
    "log"

    "github.com/IBM/sarama"
    "github.com/h3guang/alert-aggregator/internal/model"
)

type Consumer struct {
    client  sarama.ConsumerGroup
    topic   string
    handler *ConsumerHandler
}

type ConsumerHandler struct {
    ProcessFunc func(alert model.Alert) error
}

func NewConsumer(brokers []string, groupID, topic string) (*Consumer, error) {
    config := sarama.NewConfig()
    config.Consumer.Return.Errors = true
    config.Consumer.Offsets.Initial = sarama.OffsetNewest
    config.Version = sarama.V2_6_0_0

    client, err := sarama.NewConsumerGroup(brokers, groupID, config)
    if err != nil {
        return nil, err
    }

    return &Consumer{
        client:  client,
        topic:   topic,
        handler: &ConsumerHandler{},
    }, nil
}

func (c *Consumer) SetHandler(fn func(alert model.Alert) error) {
    c.handler.ProcessFunc = fn
}

func (c *Consumer) Start(ctx context.Context) error {
    for {
        if err := c.client.Consume(ctx, []string{c.topic}, c.handler); err != nil {
            log.Printf("消费错误: %v", err)
            return err
        }
    }
}

func (h *ConsumerHandler) Setup(_ sarama.ConsumerGroupSession) error { return nil }

func (h *ConsumerHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

func (h *ConsumerHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
    for msg := range claim.Messages() {
        var alert model.Alert
        if err := json.Unmarshal(msg.Value, &alert); err != nil {
            log.Printf("解析告警失败: %v", err)
            sess.MarkMessage(msg, "")
            continue
        }
        if h.ProcessFunc != nil {
            if err := h.ProcessFunc(alert); err != nil {
                log.Printf("处理告警失败: %v", err)
            }
        }
        sess.MarkMessage(msg, "")
    }
    return nil
}
