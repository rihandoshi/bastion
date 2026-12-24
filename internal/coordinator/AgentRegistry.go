package coordinator

import (
	"sync"
	"time"
)

type AgentInfo struct {
	AgentId string
	LastHeartbeat time.Time
	Cpu     int32
	Gpu     int32
	Ram     int32
}

type AgentRegistry struct {
	agents map[string]AgentInfo
	mu     sync.RWMutex
}

func NewAgentRegistry() *AgentRegistry {
	return &AgentRegistry{
		agents: make(map[string]AgentInfo),
	}
}

func (ar *AgentRegistry) AddAgent(agent AgentInfo) {
	ar.mu.Lock()
	defer ar.mu.Unlock()
	ar.agents[agent.AgentId] = agent
}

func (ar *AgentRegistry) GetAgent(agentId string) (AgentInfo, bool) {
	ar.mu.RLock()
	defer ar.mu.RUnlock()
	agent, exists := ar.agents[agentId]
	return agent, exists
}

func (ar *AgentRegistry) ListAgents() []AgentInfo {
	ar.mu.RLock()
	defer ar.mu.RUnlock()
	agents := make([]AgentInfo, 0, len(ar.agents))
	for _, agent := range ar.agents {
		agents = append(agents, agent)
	}
	return agents
}

func (ar *AgentRegistry) UpdateHeartbeat(agentId string) bool {
	ar.mu.Lock()
	defer ar.mu.Unlock()
	if agent, exists := ar.agents[agentId]; exists {
		agent.LastHeartbeat = time.Now()
		ar.agents[agentId] = agent
		return true
	} else { 
		return false
	} 
}
