package controlplane

import (
	"time"
)


type NodeStatus string

const (
    NodeOnline             NodeStatus = "online"
    NodeDisconnected       NodeStatus = "disconnected"
    NodeUnreachable        NodeStatus = "unreachable"
)


type Node struct {
    ID            string
    Hostname      string
    OS            string
    Architecture  string
    CPUCores      int
    MemoryBytes   uint64
    LastHeartbeat time.Time
	Status  NodeStatus 
}
