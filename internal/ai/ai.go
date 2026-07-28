package ai

import (
	"context"
	"fmt"
	"sync"
)

type Provider string

const (
	ProviderOpenAI    Provider = "openai"
	ProviderAnthropic Provider = "anthropic"
	ProviderLocal     Provider = "local"
)

type Client interface {
	Complete(ctx context.Context, prompt string) (string, error)
	CompleteWithHistory(ctx context.Context, messages []Message) (string, error)
}

type Message struct {
	Role    string
	Content string
}

type Config struct {
	Provider  Provider
	APIKey    string
	Model     string
	MaxTokens int
}

type Manager struct {
	mu      sync.RWMutex
	clients map[Provider]Client
	config  Config
}

func NewManager(config Config) *Manager {
	return &Manager{
		clients: make(map[Provider]Client),
		config:  config,
	}
}

func (m *Manager) RegisterClient(provider Provider, client Client) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clients[provider] = client
}

func (m *Manager) GetClient() (Client, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	client, exists := m.clients[m.config.Provider]
	if !exists {
		return nil, fmt.Errorf("no client registered for provider %s", m.config.Provider)
	}
	return client, nil
}

type PlanningAssistant struct {
	manager *Manager
}

func NewPlanningAssistant(manager *Manager) *PlanningAssistant {
	return &PlanningAssistant{
		manager: manager,
	}
}

func (a *PlanningAssistant) SuggestPlan(ctx context.Context, task string) (string, error) {
	client, err := a.manager.GetClient()
	if err != nil {
		return "", err
	}

	prompt := fmt.Sprintf("Suggest an implementation plan for: %s", task)
	return client.Complete(ctx, prompt)
}

type RuleSuggester struct {
	manager *Manager
}

func NewRuleSuggester(manager *Manager) *RuleSuggester {
	return &RuleSuggester{
		manager: manager,
	}
}

func (s *RuleSuggester) SuggestRule(ctx context.Context, capability string) (string, error) {
	client, err := s.manager.GetClient()
	if err != nil {
		return "", err
	}

	prompt := fmt.Sprintf("Suggest rules for capability: %s", capability)
	return client.Complete(ctx, prompt)
}

type Explainer struct {
	manager *Manager
}

func NewExplainer(manager *Manager) *Explainer {
	return &Explainer{
		manager: manager,
	}
}

func (e *Explainer) Explain(ctx context.Context, code string) (string, error) {
	client, err := e.manager.GetClient()
	if err != nil {
		return "", err
	}

	prompt := fmt.Sprintf("Explain this code:\n%s", code)
	return client.Complete(ctx, prompt)
}
