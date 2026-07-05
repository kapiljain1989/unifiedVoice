package integration

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

// CircuitBreaker implements the circuit breaker pattern to detect and handle
// server faults. It transitions between closed (normal), open (rejecting requests),
// and half-open (testing recovery) states.
//
// The circuit breaker opens after a threshold number of failures and remains open
// until resetAfter time has elapsed, at which point it enters half-open state.
type CircuitBreaker struct {
	failures    int
	lastFailure time.Time
	state       string
	threshold   int
	resetAfter  time.Duration
	mu          sync.Mutex
}

// NewCircuitBreaker creates a new circuit breaker with the given failure threshold
// and reset duration.
//
// The circuit breaker starts in "closed" state. After threshold consecutive failures,
// it transitions to "open". After resetAfter duration, it transitions to "half-open"
// to test recovery.
func NewCircuitBreaker(threshold int, resetAfter time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:      "closed",
		threshold:  threshold,
		resetAfter: resetAfter,
	}
}

// Allow returns true if a request should be allowed through.
// - When closed: always returns true
// - When open: returns false until resetAfter duration has passed
// - When half-open: returns true (testing recovery)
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

// RecordSuccess marks a successful operation and transitions the circuit breaker
// back to "closed" state.
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures = 0
	cb.state = "closed"
}

// RecordFailure records a failed operation. If failures reach the threshold,
// the circuit breaker transitions to "open" state.
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures++
	cb.lastFailure = time.Now()
	if cb.failures >= cb.threshold {
		cb.state = "open"
	}
}

// State returns the current state of the circuit breaker: "closed", "open", or "half-open".
func (cb *CircuitBreaker) State() string {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

// pooledClient wraps an MCPClient with reference counting, circuit breaking, and idle tracking.
type pooledClient struct {
	client   *MCPClient
	refCount atomic.Int32
	lastUsed time.Time
	breaker  *CircuitBreaker
}

// MCPConnectionPool manages a pool of MCP client connections, caching them by server URI.
//
// The pool tracks reference counts, detects unavailable servers via circuit breakers,
// and evicts idle connections after 5 minutes.
//
// Example usage:
//
//	pool := NewMCPConnectionPool()
//	defer pool.CloseAll()
//
//	client, err := pool.Get(ctx, serverURI, config, cred)
//	if err != nil {
//		return err
//	}
//	defer pool.Release(serverURI)
//
//	result, err := client.CallTool(ctx, "my_tool", args)
//	if err != nil {
//		pool.RecordFailure(serverURI)
//	} else {
//		pool.RecordSuccess(serverURI)
//	}
type MCPConnectionPool struct {
	clients map[string]*pooledClient
	mu      sync.RWMutex
	maxIdle time.Duration
}

// NewMCPConnectionPool creates a new MCP connection pool.
// Connections idle for more than 5 minutes are automatically evicted by CleanupIdle.
func NewMCPConnectionPool() *MCPConnectionPool {
	return &MCPConnectionPool{
		clients: make(map[string]*pooledClient),
		maxIdle: 5 * time.Minute,
	}
}

// Get retrieves or creates an MCP client connection to the given server URI.
//
// If a cached connection exists and its circuit breaker allows requests, the cached
// client is returned with its reference count incremented. Otherwise, a new connection
// is created, initialized, and cached.
//
// The circuit breaker is checked; if open, an error is returned without creating a new client.
//
// New clients are initialized and tested (ListTools is called). If initialization fails,
// the connection is closed and an error is returned.
//
// Returns an error if:
// - The circuit breaker is open for the server
// - Transport creation fails
// - Client initialization fails
// - Tool listing fails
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

// Release decrements the reference count for a client from Get.
// It should be called after the client is no longer needed.
// The client remains cached until it becomes idle for maxIdle duration.
func (p *MCPConnectionPool) Release(serverURI string) {
	p.mu.RLock()
	pc, ok := p.clients[serverURI]
	p.mu.RUnlock()
	if ok {
		pc.refCount.Add(-1)
	}
}

// RecordFailure records a failed operation for a server's circuit breaker.
// If failures accumulate to the threshold, the circuit breaker opens.
func (p *MCPConnectionPool) RecordFailure(serverURI string) {
	p.mu.RLock()
	pc, ok := p.clients[serverURI]
	p.mu.RUnlock()
	if ok {
		pc.breaker.RecordFailure()
	}
}

// RecordSuccess records a successful operation and resets the circuit breaker
// for the server to "closed" state.
func (p *MCPConnectionPool) RecordSuccess(serverURI string) {
	p.mu.RLock()
	pc, ok := p.clients[serverURI]
	p.mu.RUnlock()
	if ok {
		pc.breaker.RecordSuccess()
	}
}

// CloseAll closes all cached client connections and clears the pool.
// It should be called when the pool is no longer needed.
func (p *MCPConnectionPool) CloseAll() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for uri, pc := range p.clients {
		pc.client.Close()
		delete(p.clients, uri)
	}
}

// CleanupIdle closes and removes cached connections that have not been used
// for more than maxIdle duration and have no active references.
// This should be called periodically to free resources.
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
