package aggregator

import (
    "sync"
    "time"

    "github.com/h3guang/alert-aggregator/internal/model"
)

type Config struct {
    TimeWindow int `yaml:"time_window"`
    MinCount   int `yaml:"min_count"`
    MaxBurst   int `yaml:"max_burst"`
}

type Aggregator struct {
    config Config
    cache  map[model.AlertKey]*model.AggregatedAlert
    mu     sync.RWMutex
}

func New(config Config) *Aggregator {
    return &Aggregator{
        config: config,
        cache:  make(map[model.AlertKey]*model.AggregatedAlert),
    }
}

func (a *Aggregator) Add(alert model.Alert) *model.AggregatedAlert {
    a.mu.Lock()
    defer a.mu.Unlock()

    key := a.generateKey(alert)

    if existing, ok := a.cache[key]; ok {
        existing.Count++
        existing.LastSeen = alert.Timestamp
        if alert.Owner != "" {
            existing.Owners = appendIfMissing(existing.Owners, alert.Owner)
        }
        if alert.Team != "" {
            existing.Teams = appendIfMissing(existing.Teams, alert.Team)
        }

        if alert.Timestamp.Sub(existing.FirstSeen) > time.Duration(a.config.TimeWindow)*time.Second {
            existing.Severity = upgradeSeverity(existing.Count, existing.Severity)
            result := *existing
            delete(a.cache, key)
            return &result
        }
        return nil
    }

    aggregated := &model.AggregatedAlert{
        Key:       key,
        Count:     1,
        FirstSeen: alert.Timestamp,
        LastSeen:  alert.Timestamp,
        Severity:  alert.Severity,
        Owners:    []string{alert.Owner},
        Teams:     []string{alert.Team},
        Sample:    alert,
    }
    a.cache[key] = aggregated
    return nil
}

func (a *Aggregator) Flush() []model.AggregatedAlert {
    a.mu.Lock()
    defer a.mu.Unlock()

    var results []model.AggregatedAlert
    now := time.Now()

    for key, alert := range a.cache {
        if now.Sub(alert.FirstSeen) > time.Duration(a.config.TimeWindow)*time.Second {
            alert.Severity = upgradeSeverity(alert.Count, alert.Severity)
            results = append(results, *alert)
            delete(a.cache, key)
        }
    }
    return results
}

func (a *Aggregator) generateKey(alert model.Alert) model.AlertKey {
    return model.AlertKey{
        Source:    alert.Source,
        RuleName:  alert.RuleName,
        SrcIP:     alert.SrcIP,
        DstIP:     alert.DstIP,
        PodName:   alert.PodName,
        Namespace: alert.Namespace,
    }
}

func appendIfMissing(slice []string, item string) []string {
    if item == "" {
        return slice
    }
    for _, v := range slice {
        if v == item {
            return slice
        }
    }
    return append(slice, item)
}
