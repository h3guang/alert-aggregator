package main

import (
    "context"
    "encoding/json"
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"

    "gopkg.in/yaml.v3"

    "github.com/h3guang/alert-aggregator/internal/aggregator"
    "github.com/h3guang/alert-aggregator/internal/model"
    "github.com/h3guang/alert-aggregator/pkg/kafka"
)

type Config struct {
    Aggregator aggregator.Config `yaml:"aggregator"`
    Kafka      struct {
        Brokers []string `yaml:"brokers"`
        GroupID string   `yaml:"group_id"`
        Topic   string   `yaml:"topic"`
    } `yaml:"kafka"`
    Output struct {
        FilePath string `yaml:"file_path"`
    } `yaml:"output"`
}

func main() {
    data, err := os.ReadFile("configs/config.yaml")
    if err != nil {
        log.Fatalf("读取配置失败: %v", err)
    }

    var config Config
    if err := yaml.Unmarshal(data, &config); err != nil {
        log.Fatalf("解析配置失败: %v", err)
    }

    agg := aggregator.New(config.Aggregator)

    consumer, err := kafka.NewConsumer(
        config.Kafka.Brokers,
        config.Kafka.GroupID,
        config.Kafka.Topic,
    )
    if err != nil {
        log.Fatalf("创建Kafka消费者失败: %v", err)
    }

    consumer.SetHandler(func(alert model.Alert) error {
        result := agg.Add(alert)
        if result != nil {
            output, _ := json.Marshal(result)
            log.Printf("聚合告警: %s", output)

            if config.Output.FilePath != "" {
                f, err := os.OpenFile(config.Output.FilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
                if err == nil {
                    f.WriteString(string(output) + "\n")
                    f.Close()
                }
            }
        }
        return nil
    })

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    go func() {
        ticker := time.NewTicker(30 * time.Second)
        defer ticker.Stop()
        for {
            select {
            case <-ticker.C:
                results := agg.Flush()
                for _, alert := range results {
                    output, _ := json.Marshal(alert)
                    log.Printf("定时刷新: %s", output)
                }
            case <-ctx.Done():
                return
            }
        }
    }()

    go func() {
        if err := consumer.Start(ctx); err != nil {
            log.Fatalf("启动消费者失败: %v", err)
        }
    }()

    log.Println("Alert Aggregator 已启动")

    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    <-sigChan

    log.Println("正在关闭...")
    cancel()
    time.Sleep(2 * time.Second)
}
