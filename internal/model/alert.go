package model

import "time"

type Alert struct {
    ID         string    `json:"id"`
    Source     string    `json:"source"`
    RuleName   string    `json:"rule_name"`
    Severity   string    `json:"severity"`
    SrcIP      string    `json:"src_ip"`
    DstIP      string    `json:"dst_ip"`
    PodName    string    `json:"pod_name"`
    Namespace  string    `json:"namespace"`
    Owner      string    `json:"owner"`
    Team       string    `json:"team"`
    Message    string    `json:"message"`
    Timestamp  time.Time `json:"timestamp"`
}

type AlertKey struct {
    Source    string
    RuleName  string
    SrcIP     string
    DstIP     string
    PodName   string
    Namespace string
}

type AggregatedAlert struct {
    Key       AlertKey  `json:"key"`
    Count     int       `json:"count"`
    FirstSeen time.Time `json:"first_seen"`
    LastSeen  time.Time `json:"last_seen"`
    Severity  string    `json:"severity"`
    Owners    []string  `json:"owners"`
    Teams     []string  `json:"teams"`
    Sample    Alert     `json:"sample"`
}
