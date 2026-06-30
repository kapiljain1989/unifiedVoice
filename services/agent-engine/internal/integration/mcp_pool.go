package integration

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type CircuitBreaker struct {
	failures    int
	lastFailure time.Time
	state       string
	threshold   int
	resetAfter  time.Duration
	mu          sync.Mutex
}

func NewCircuitBreaker(threshold int, resetAfter time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:      "closed",
		threshold:  threshold,
		resetAfter: resetAfter,
	}
}

func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case "open":
		if time.Since(cb.lastFailure) > cb.resetAfter {
			cb.state = "half-open"
			return true
		}
		return false
	case "half-open":
		return true
	default:
		return true
	}
}

func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures = 0
	cb.state = "closed"
}

func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures++
	cb.lastFailure = time.Now()
	if cb.failures >= cb.threshold {
		cb.state = "open"
	}
}

func (cb *CircuitBreaker) State() string {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

type pooledClient struct {
	client   *MCPClient
	refCount atomic.Int32
	lastUsed time.Time
	breaker  *CircuitBreaker
}

type MCPConnectionPool struct {
	clients map[string]*pooledClient
	mu      sync.RWMutex
	maxIdle time.Duration
}

func NewMCPConnectionPool() *MCPConnectionPool {
	return &MCPConnectionPool{
		clients: make(map[string]*pooledClient),
		maxIdle: 5 * time.Minute,
	}
}

func (p *MCPConnectionPool) Get(ctx context.Context, serverURI string, config domain.ConnectionConfig, cred *domain.DecryptedCredential) (*MCPClient, error) {
	p.mu.RLock()
	if pc, ok := p.clients[serverURI]; ok {
		if pc.breaker.Allow() {
			pc.refCount.Add(1)
			pc.lastUsed = time.Now()
			p.mu.RUnlock()
			return pc.client, nil
		}
		p.mu.RUnlock()
		return nil, fmt.Errorf("circuit breaker open for %s", serverURI)
	}
	p.mu.RUnlock()

	transport, err := p.createTransport(config, cred)
	if err != nil {
		return nil, fmt.Errorf("creating transport for %s: %w", serverURI, err)
	}

	client := NewMCPClient(transport, serverURI)
	if err := client.Initialize(ctx); err != nil {
		transport.Close()
		return nil, fmt.Errorf("initializing MCP client for %s: %w", serverURI, err)
	}

	if _, err := client.ListTools(ctx); err != nil {
		client.Close()
		return nil, fmt.Errorf("listing tools for %s: %w", serverURI, err)
	}

	pc := &pooledClient{
		client:   client,
		lastUsed: time.Now(),
		breaker:  NewCircuitBreaker(3, 60*time.Second),
	}
	pc.refCount.Store(1)

	p.mu.Lock()
	p.clients[serverURI] = pc
	p.mu.Unlock()

	return client, nil
}

func (p *MCPConnectionPool) Release(serverURI string) {
	p.mu.RLock()
	pc, ok := p.clients[serverURI]
	p.mu.RUnlock()
	if ok {
		pc.refCount.Add(-1)
	}
}

func (p *MCPConnectionPool) RecordFailure(serverURI string) {
	p.mu.RLock()
	pc, ok := p.clients[serverURI]
	p.mu.RUnlock()
	if ok {
		pc.breaker.RecordFailure()
	}
}

func (p *MCPConnectionPool) RecordSuccess(serverURI string) {
	p.mu.RLock()
	pc, ok := p.clients[serverURI]
	p.mu.RUnlock()
	if ok {
		pc.breaker.RecordSuccess()
	}
}

func (p *MCPConnectionPool) CloseAll() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for uri, pc := range p.clients {
		pc.client.Close()
		delete(p.clients, uri)
	}
}

func (p *MCPConnectionPool) CleanupIdle() {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	for uri, pc := range p.clients {
		if pc.refCount.Load() == 0 && now.Sub(pc.lastUsed) > p.maxIdle {
			pc.client.Close()
			delete(p.clients, uri)
		}
	}
}

func (p *MCPConnectionPool) createTransport(config domain.ConnectionConfig, cred *domain.DecryptedCredential) (Transport, error) {
	switch config.Transport {
	case "stdio":
		return NewStdioTransport(config.Command, config.Args, nil)
	case "sse":
		baseURL := cred.BaseURL
		if baseURL == "" {
			return nil, fmt.Errorf("SSE transport requires base URL")
		}
		return NewSSETransport(baseURL)
	case "http", "streamable-http":
		baseURL := cred.BaseURL
		if baseURL == "" {
			return nil, fmt.Errorf("HTTP transport requires base URL")
		}
		return NewStreamableHTTPTransport(baseURL), nil
	default:
		if config.Command != "" {
			return NewStdioTransport(config.Command, config.Args, nil)
		}
		return nil, fmt.Errorf("unknown transport type: %s", config.Transport)
	}
}
