package service

import (
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"sync"
	"testing"
	"time"
)

// TestConcurrentEventAppendAllSurvive 验证事件存储并发追加不丢条。
func TestConcurrentEventAppendAllSurvive(t *testing.T) {
	store := repository.NewEventStore()
	const total = 32
	var group sync.WaitGroup
	for index := 0; index < total; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			store.Append(model.NewEvent("evt", model.EventObservationCreated, "obs", time.Now()))
		}()
	}
	group.Wait()
	if got := store.Size(); got != total {
		t.Fatalf("event count = %d, want %d", got, total)
	}
}

// TestConcurrentObservationsAllPersisted 验证并发提交观测时，每条观测都落库、
// 事件数与观测数一致、ID 全局唯一，复核队列不缺项。重试路径同样不得丢条。
func TestConcurrentObservationsAllPersisted(t *testing.T) {
	svc := newTestService()
	const total = 64

	ids := make([]string, total)
	var group sync.WaitGroup
	for index := 0; index < total; index++ {
		group.Add(1)
		go func(i int) {
			defer group.Done()
			item, err := svc.CreateObservation("ridge", "lichen", []string{"flora"})
			if err != nil {
				t.Errorf("create %d: %v", i, err)
				return
			}
			ids[i] = item.ID
		}(index)
	}
	group.Wait()

	// 观测全部落库
	if queue := svc.Queue("", ""); len(queue) != total {
		t.Fatalf("queue = %d, want %d", len(queue), total)
	}

	// 每条观测恰好一条创建事件
	if got := svc.EventCount(); got != total {
		t.Fatalf("event count = %d, want %d", got, total)
	}

	// ID 全局唯一
	seen := make(map[string]struct{}, total)
	for _, id := range ids {
		if id == "" {
			t.Fatal("empty id")
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate id %s", id)
		}
		seen[id] = struct{}{}
	}
}

// TestConcurrentRetryBatchNoLoss 验证并发重试场景下观测与事件同样完整，
// 复现"重试后现象更明显"的原始报告路径。
func TestConcurrentRetryBatchNoLoss(t *testing.T) {
	const workers = 8
	const perWorker = 16
	const total = workers * perWorker

	// 所有工作线程共用同一 service 实例，真实模拟多观测员并发重试
	svc := newTestService()
	values := make([]model.Observation, total)
	for i := range values {
		values[i] = model.Observation{Location: "ridge", Description: "lichen", Tags: []string{"flora"}}
	}

	results := make([]BatchResult, workers)
	var group sync.WaitGroup
	for w := 0; w < workers; w++ {
		group.Add(1)
		go func(i int) {
			defer group.Done()
			// 切片互不重叠，各自重试提交
			start := i * perWorker
			results[i] = svc.RetryBatch(values[start:start+perWorker], 2)
		}(w)
	}
	group.Wait()

	created := 0
	for _, r := range results {
		if !r.Complete() {
			t.Errorf("unexpected failures: %v", r.Failed)
		}
		created += r.SuccessCount()
	}
	if created != total {
		t.Fatalf("created = %d, want %d", created, total)
	}
	if queue := svc.Queue("", ""); len(queue) != total {
		t.Fatalf("queue = %d, want %d", len(queue), total)
	}
	if got := svc.EventCount(); got != total {
		t.Fatalf("event count = %d, want %d", got, total)
	}
}
