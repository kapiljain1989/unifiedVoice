package e2e

import (
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestZIngressRateLimiting(t *testing.T) {
	var got429 atomic.Int32
	var mu sync.Mutex
	var statuses []int

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req, _ := http.NewRequest("POST", "http://localhost/v1/auth/login", strings.NewReader(`{"email":"rate@test.com","password":"x"}`))
			req.Header.Set("Content-Type", "application/json")
			resp, err := httpClient.Do(req)
			if err != nil {
				return
			}
			defer resp.Body.Close()
			mu.Lock()
			statuses = append(statuses, resp.StatusCode)
			mu.Unlock()
			if resp.StatusCode == 429 {
				got429.Add(1)
			}
		}()
	}
	wg.Wait()

	t.Logf("responses: %v", statuses)
	assert.Greater(t, int(got429.Load()), 0, "should receive at least one 429 from rate limiting (burst=10, sent 20)")
}
