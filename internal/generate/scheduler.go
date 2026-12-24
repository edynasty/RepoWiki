package generate

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
)

// Scheduling strategies for parallel task execution.
const (
	// SchedulePrefixAffinity (default / Hybrid Strategy E): groups tasks by
	// module/prefix neighborhood into worker-local affinity queues with
	// work-stealing and single-flight cold-prefix staggering so concurrent
	// workers warm the shared static prefix once instead of N cold misses.
	SchedulePrefixAffinity = "prefix-affinity"
	// ScheduleIndependent (Strategy A baseline): flat FIFO worker channel with
	// no grouping and no cold-start staggering.
	ScheduleIndependent = "independent"
	// ScheduleModuleGroup (Strategy B): groups related module tasks together
	// without cold-start staggering.
	ScheduleModuleGroup = "module-group"
)

// taskAffinityGroup computes a deterministic neighborhood key for grouping
// tasks that share similar repository structure and prompt prefixes.
func taskAffinityGroup(t plan.Task) string {
	id := strings.TrimSpace(t.ID)
	if id == "" {
		return "misc"
	}
	parts := strings.Split(id, "/")
	if len(parts) >= 2 {
		// Group modules under the same top-level package/directory together
		// (e.g. "modules/internal-a" or "modules/pkg/...").
		head := parts[0]
		second := parts[1]
		if idx := strings.IndexAny(second, "-_"); idx > 0 {
			return head + "/" + second[:idx]
		}
		return head + "/" + second
	}
	if t.Kind != "" {
		return string(t.Kind)
	}
	return id
}

// buildAffinityQueues partitions tasks deterministically across nWorkers local
// queues so tasks in the same affinity group land on the same worker while
// keeping queue lengths balanced (longest-processing-time-like bin packing by
// group size, with deterministic tie-breaking).
func buildAffinityQueues(tasks []plan.Task, nWorkers int) [][]plan.Task {
	if nWorkers <= 1 || len(tasks) <= 1 {
		return [][]plan.Task{append([]plan.Task(nil), tasks...)}
	}
	groups := map[string][]plan.Task{}
	var groupKeys []string
	for _, t := range tasks {
		g := taskAffinityGroup(t)
		if _, ok := groups[g]; !ok {
			groupKeys = append(groupKeys, g)
		}
		groups[g] = append(groups[g], t)
	}
	// Preserve stable ordering within each group and across groups (largest
	// groups first for load balance, tie-break alphabetically).
	sort.Slice(groupKeys, func(i, j int) bool {
		li, lj := len(groups[groupKeys[i]]), len(groups[groupKeys[j]])
		if li != lj {
			return li > lj
		}
		return groupKeys[i] < groupKeys[j]
	})

	queues := make([][]plan.Task, nWorkers)
	for _, gk := range groupKeys {
		// Pick the worker queue with the fewest assigned tasks so far.
		best := 0
		for w := 1; w < nWorkers; w++ {
			if len(queues[w]) < len(queues[best]) {
				best = w
			}
		}
		queues[best] = append(queues[best], groups[gk]...)
	}
	return queues
}

// coldPrefixGate lets the first worker dispatch real work ahead of the others.
// Release indicates a settled attempt (or inability to dispatch), not observed
// provider cache warmth. The delay is bounded and sends no warmup request.
type coldPrefixGate struct {
	once    sync.Once
	ch      chan struct{}
	timeout time.Duration
}

func newColdPrefixGate(timeout time.Duration) *coldPrefixGate {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &coldPrefixGate{ch: make(chan struct{}), timeout: timeout}
}

// Release lets sibling workers dispatch. It is safe to signal more than once.
func (g *coldPrefixGate) Release() {
	if g == nil {
		return
	}
	g.once.Do(func() { close(g.ch) })
}

// Wait blocks until Release is called, ctx is cancelled, or the bounded
// stagger timeout expires (so slow/offline tasks never deadlock).
func (g *coldPrefixGate) Wait(ctx context.Context) {
	if g == nil {
		return
	}
	timer := time.NewTimer(g.timeout)
	defer timer.Stop()
	select {
	case <-g.ch:
	case <-ctx.Done():
	case <-timer.C:
	}
}

// runPhaseAffinity executes tasks in one dependency phase across nWorkers with
// worker-local prefix affinity queues, work-stealing, and optional single-flight
// cold-prefix staggering.
func (r *runner) runPhaseAffinity(ctx context.Context, tasks []plan.Task, strategy string) {
	nWorkers := min(r.o.Concurrency, len(tasks))
	if nWorkers <= 0 {
		nWorkers = 1
	}

	// Emit task.queued events upfront so monitors know the planned queue.
	for _, t := range tasks {
		r.emit(observe.Event{
			Type:   observe.EventTaskQueued,
			TaskID: t.ID,
			Status: "queued",
			Meta:   map[string]any{"action": t.Action, "phase": t.Phase, "affinity_group": taskAffinityGroup(t)},
		})
	}

	if strategy == ScheduleIndependent {
		r.runPhaseIndependent(ctx, tasks, nWorkers)
		return
	}

	var qMu sync.Mutex
	queues := buildAffinityQueues(tasks, nWorkers)

	popTask := func(workerIdx int) (plan.Task, bool) {
		qMu.Lock()
		defer qMu.Unlock()
		// 1. Prefer worker's own prefix-affinity queue.
		if len(queues[workerIdx]) > 0 {
			t := queues[workerIdx][0]
			queues[workerIdx] = queues[workerIdx][1:]
			return t, true
		}
		// 2. Work-steal from the longest non-empty sibling queue so idle
		// workers never leave concurrency on the table.
		best := -1
		for i := range queues {
			if len(queues[i]) > 0 && (best < 0 || len(queues[i]) > len(queues[best])) {
				best = i
			}
		}
		if best < 0 {
			return plan.Task{}, false
		}
		// Steal from the tail of the victim queue to preserve victim's front
		// affinity group locality!
		last := len(queues[best]) - 1
		t := queues[best][last]
		queues[best] = queues[best][:last]
		return t, true
	}

	// The built-in OMP preset also has a shared prefix and reports when
	// its first model turn ends. Other external commands own their routing.
	_, embedded := r.o.Executor.(*ModelExecutor)
	agent, external := r.o.Executor.(*AgentExecutor)
	shared := embedded || external && agent.sharesOMPPrefix()
	useStagger := shared && strategy == SchedulePrefixAffinity && nWorkers > 1 && r.coldGate != nil

	var wg sync.WaitGroup
	for i := 0; i < nWorkers; i++ {
		wg.Add(1)
		workerIdx := i
		workerID := fmt.Sprintf("W%d", workerIdx+1)
		go func() {
			defer wg.Done()
			r.emit(observe.Event{Type: observe.EventWorkerStarted, WorkerID: workerID, Status: "started"})
			defer r.emit(observe.Event{Type: observe.EventWorkerStopped, WorkerID: workerID, Status: "stopped"})

			if useStagger && workerIdx == 0 {
				defer r.coldGate.Release()
			}
			if useStagger && workerIdx > 0 {
				r.emit(observe.Event{Type: observe.EventWorkerIdle, WorkerID: workerID, Status: "waiting_cold_prefix"})
				r.coldGate.Wait(ctx)
			}

			for {
				if ctx.Err() != nil {
					r.setStop("interrupted")
					return
				}
				t, ok := popTask(workerIdx)
				if !ok {
					return
				}
				if r.stopped() != "" || r.o.Executor.Meter().Exhausted() {
					if r.stopped() == "" {
						r.setStop("budget exhausted")
					}
					r.record(TaskReport{ID: t.ID, Action: t.Action, Status: StatusSkipped, WorkerID: workerID})
					r.emit(observe.Event{Type: observe.EventTaskSkipped, TaskID: t.ID, WorkerID: workerID, Status: StatusSkipped})
					continue
				}
				tr := r.runTask(ctx, t, workerID)
				r.record(tr)
				if useStagger && workerIdx == 0 {
					r.coldGate.Release()
				}
				r.emit(observe.Event{Type: observe.EventWorkerIdle, WorkerID: workerID, Status: "idle"})
			}
		}()
	}
	wg.Wait()
}

func (r *runner) runPhaseIndependent(ctx context.Context, tasks []plan.Task, nWorkers int) {
	work := make(chan plan.Task)
	var wg sync.WaitGroup
	for i := 0; i < nWorkers; i++ {
		wg.Add(1)
		workerID := fmt.Sprintf("W%d", i+1)
		go func() {
			defer wg.Done()
			r.emit(observe.Event{Type: observe.EventWorkerStarted, WorkerID: workerID, Status: "started"})
			defer r.emit(observe.Event{Type: observe.EventWorkerStopped, WorkerID: workerID, Status: "stopped"})
			for t := range work {
				if r.stopped() != "" || r.o.Executor.Meter().Exhausted() {
					if r.stopped() == "" {
						r.setStop("budget exhausted")
					}
					r.record(TaskReport{ID: t.ID, Action: t.Action, Status: StatusSkipped, WorkerID: workerID})
					r.emit(observe.Event{Type: observe.EventTaskSkipped, TaskID: t.ID, WorkerID: workerID, Status: StatusSkipped})
					continue
				}
				r.record(r.runTask(ctx, t, workerID))
				r.emit(observe.Event{Type: observe.EventWorkerIdle, WorkerID: workerID, Status: "idle"})
			}
		}()
	}
	for _, t := range tasks {
		if ctx.Err() != nil {
			r.setStop("interrupted")
			break
		}
		if r.stopped() != "" {
			break
		}
		if r.o.Executor.Meter().Exhausted() {
			r.setStop("budget exhausted")
			break
		}
		select {
		case work <- t:
		case <-ctx.Done():
			r.setStop("interrupted")
		}
		if r.stopped() != "" || ctx.Err() != nil {
			break
		}
	}
	close(work)
	wg.Wait()
}
