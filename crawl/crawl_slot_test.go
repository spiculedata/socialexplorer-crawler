package crawl

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestCrawlSlotAllowsSingleHolder verifies the slot's basic exclusivity: one
// holder reserves it, further attempts fail until it is released.
func TestCrawlSlotAllowsSingleHolder(t *testing.T) {
	// Ensure a clean slot for this test even if another test leaked a hold.
	ReleaseCrawlSlot()
	defer ReleaseCrawlSlot()

	assert.True(t, TryAcquireCrawlSlot(), "first acquire should succeed on a free slot")
	assert.False(t, TryAcquireCrawlSlot(), "second acquire must fail while the slot is held")

	ReleaseCrawlSlot()
	assert.True(t, TryAcquireCrawlSlot(), "acquire should succeed again after release")
}

// TestCrawlSlotSerializesConcurrentJobs simulates overlapping crawl jobs
// racing for the slot. Only one job may hold it at any time, which is what
// keeps concurrent jobs from sharing — and closing — the process-wide
// connection pool.
func TestCrawlSlotSerializesConcurrentJobs(t *testing.T) {
	ReleaseCrawlSlot()
	defer ReleaseCrawlSlot()

	const jobs = 8
	var (
		wg          sync.WaitGroup
		holder      atomic.Int32
		maxHolder   atomic.Int32
		acquired    atomic.Int32
		released    atomic.Int32
		jobDone     = make(chan struct{}, jobs)
		stopPolling = make(chan struct{})
	)

	// Watcher: fails the test if more than one job ever holds the slot.
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		ticker := time.NewTicker(time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if h := holder.Load(); h > maxHolder.Load() {
					maxHolder.Store(h)
				}
			case <-stopPolling:
				return
			}
		}
	}()

	for i := 0; i < jobs; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			AcquireCrawlSlot()
			acquired.Add(1)
			holder.Add(1)
			// Hold the slot briefly to force real contention.
			time.Sleep(2 * time.Millisecond)
			holder.Add(-1)
			ReleaseCrawlSlot()
			released.Add(1)
			jobDone <- struct{}{}
		}()
	}

	// Wait for all jobs to finish.
	for i := 0; i < jobs; i++ {
		select {
		case <-jobDone:
		case <-time.After(10 * time.Second):
			t.Fatal("timed out waiting for jobs to complete")
		}
	}
	close(stopPolling)
	<-watcherDone
	wg.Wait()

	if h := holder.Load(); h > maxHolder.Load() {
		maxHolder.Store(h)
	}

	assert.Equal(t, int32(jobs), acquired.Load(), "every job must eventually acquire the slot")
	assert.Equal(t, int32(jobs), released.Load(), "every job must release the slot")
	assert.LessOrEqual(t, maxHolder.Load(), int32(1), "at most one job may hold the slot at any time")
}
