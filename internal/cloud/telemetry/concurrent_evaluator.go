package telemetry

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/abmarcum/multi-cloud-provider/internal/cloud/pricing"
	"github.com/abmarcum/multi-cloud-provider/internal/cloud/security"
)

// EvalTask defines a concurrent evaluation task
type EvalTask struct {
	ResourceName string
	ProviderType string
	ResourceType string
	Public       bool
	Encrypted    bool
}

// EvalResult holds findings from a concurrent evaluation task
type EvalResult struct {
	ResourceName string
	Findings     []security.SecurityAuditFinding
	CostEstimate float64
}

// ConcurrentEvaluator evaluates security audits and cost estimates in parallel with a fixed worker pool
func ConcurrentEvaluator(ctx context.Context, tasks []EvalTask) []EvalResult {
	results := make([]EvalResult, len(tasks))
	if len(tasks) == 0 {
		return results
	}

	maxWorkers := runtime.NumCPU() * 2
	if maxWorkers < 4 {
		maxWorkers = 4
	}
	if maxWorkers > len(tasks) {
		maxWorkers = len(tasks)
	}

	var nextIdx atomic.Int64
	var wg sync.WaitGroup
	wg.Add(maxWorkers)

	for w := 0; w < maxWorkers; w++ {
		go func() {
			defer wg.Done()
			for {
				idx := int(nextIdx.Add(1) - 1)
				if idx >= len(tasks) {
					return
				}
				t := tasks[idx]
				if ctx.Err() != nil {
					results[idx] = EvalResult{ResourceName: t.ResourceName}
					continue
				}

				findings := security.AuditResource(t.ProviderType, t.ResourceType, t.ResourceName, t.Public, t.Encrypted)
				cost := pricing.EstimateMonthlyCost(t.ProviderType, t.ResourceType, "medium")

				results[idx] = EvalResult{
					ResourceName: t.ResourceName,
					Findings:     findings,
					CostEstimate: cost,
				}
			}
		}()
	}

	wg.Wait()
	return results
}
