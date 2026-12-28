package mytrade

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

func waitCacheInflight(t *testing.T, c *exchangeInfoCache, n int32) {
	t.Helper()
	for c.inflight.Load() < n {
		runtime.Gosched()
	}
}

type testExchangeInfoSnapshot struct {
	cache exchangeInfoCache
	value atomic.Value
}

func (s *testExchangeInfoSnapshot) current() string {
	var got string
	s.cache.snapshot(func() {
		if v := s.value.Load(); v != nil {
			got = v.(string)
		}
	})
	return got
}

func (s *testExchangeInfoSnapshot) loadValue(v string, started chan struct{}, release <-chan struct{}, loadErr error, loads *atomic.Int32) func() error {
	return func() error {
		loads.Add(1)
		if started != nil {
			select {
			case <-started:
			default:
				close(started)
			}
		}
		if release != nil {
			<-release
		}
		if loadErr != nil {
			return loadErr
		}
		s.cache.publish(func() {
			s.value.Store(v)
		})
		return nil
	}
}

func TestExchangeInfoCache_EnsureLoadedOnceUnderConcurrency(t *testing.T) {
	s := &testExchangeInfoSnapshot{}
	var loads atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	load := s.loadValue("v1", started, release, nil, &loads)

	var ready sync.WaitGroup
	ready.Add(1)
	start := make(chan struct{})
	var done sync.WaitGroup
	done.Add(16)
	errCh := make(chan error, 16)
	go func() {
		defer done.Done()
		ready.Done()
		<-start
		errCh <- s.cache.ensureLoaded(load)
	}()
	ready.Wait()
	close(start)
	<-started
	for i := 1; i < 16; i++ {
		go func() {
			defer done.Done()
			errCh <- s.cache.ensureLoaded(load)
		}()
	}
	waitCacheInflight(t, &s.cache, 16)
	close(release)
	done.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatalf("ensureLoaded failed: %v", err)
		}
	}
	if got := loads.Load(); got != 1 {
		t.Fatalf("concurrent first load should run once, got %d", got)
	}
	if !s.cache.isLoaded() {
		t.Fatal("cache should be loaded after first success")
	}
	if s.current() != "v1" {
		t.Fatalf("snapshot=%q want v1", s.current())
	}

	if err := s.cache.ensureLoaded(load); err != nil {
		t.Fatalf("ensureLoaded after success failed: %v", err)
	}
	if got := loads.Load(); got != 1 {
		t.Fatalf("ensureLoaded must not reload after success, got %d", got)
	}
}

func TestExchangeInfoCache_RefreshKeepsOldSnapshotUntilPublish(t *testing.T) {
	s := &testExchangeInfoSnapshot{}
	var loads atomic.Int32
	if err := s.cache.ensureLoaded(s.loadValue("old", nil, nil, nil, &loads)); err != nil {
		t.Fatalf("first load failed: %v", err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	refreshDone := make(chan error, 1)
	go func() {
		refreshDone <- s.cache.refresh(s.loadValue("new", started, release, nil, &loads))
	}()
	<-started

	if err := s.cache.ensureLoaded(s.loadValue("should-not-run", nil, nil, nil, &loads)); err != nil {
		t.Fatalf("ensureLoaded during refresh failed: %v", err)
	}
	if s.current() != "old" {
		t.Fatalf("readers must keep old snapshot during refresh, got %q", s.current())
	}
	if got := loads.Load(); got != 2 {
		t.Fatalf("refresh should start one extra load, got %d", got)
	}

	close(release)
	if err := <-refreshDone; err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if s.current() != "new" {
		t.Fatalf("snapshot=%q want new", s.current())
	}
}

func TestExchangeInfoCache_FailedRefreshKeepsOldSnapshot(t *testing.T) {
	s := &testExchangeInfoSnapshot{}
	var loads atomic.Int32
	if err := s.cache.ensureLoaded(s.loadValue("old", nil, nil, nil, &loads)); err != nil {
		t.Fatalf("first load failed: %v", err)
	}

	wantErr := errors.New("refresh failed")
	if err := s.cache.refresh(s.loadValue("new", nil, nil, wantErr, &loads)); !errors.Is(err, wantErr) {
		t.Fatalf("refresh error=%v want %v", err, wantErr)
	}
	if !s.cache.isLoaded() {
		t.Fatal("failed refresh must keep cache loaded")
	}
	if s.current() != "old" {
		t.Fatalf("failed refresh must keep old snapshot, got %q", s.current())
	}
}

func TestExchangeInfoCache_EnsureLoadedSkipsReloadAfterPublish(t *testing.T) {
	s := &testExchangeInfoSnapshot{}
	var loads atomic.Int32
	if err := s.cache.ensureLoaded(s.loadValue("v1", nil, nil, nil, &loads)); err != nil {
		t.Fatalf("first load failed: %v", err)
	}

	if err := s.cache.loadIfNeeded(s.loadValue("v2", nil, nil, nil, &loads)); err != nil {
		t.Fatalf("loadIfNeeded after publish failed: %v", err)
	}
	if got := loads.Load(); got != 1 {
		t.Fatalf("published cache should skip reload, got %d", got)
	}
	if s.current() != "v1" {
		t.Fatalf("snapshot=%q want v1", s.current())
	}
}

func TestExchangeInfoCache_FailedFirstLoadStaysUnloaded(t *testing.T) {
	s := &testExchangeInfoSnapshot{}
	var loads atomic.Int32
	wantErr := errors.New("first load failed")
	if err := s.cache.ensureLoaded(s.loadValue("v1", nil, nil, wantErr, &loads)); !errors.Is(err, wantErr) {
		t.Fatalf("first load error=%v want %v", err, wantErr)
	}
	if s.cache.isLoaded() {
		t.Fatal("failed first load must stay unloaded")
	}

	if err := s.cache.ensureLoaded(s.loadValue("v1", nil, nil, nil, &loads)); err != nil {
		t.Fatalf("retry after failed first load failed: %v", err)
	}
	if !s.cache.isLoaded() || s.current() != "v1" {
		t.Fatalf("retry should publish snapshot, loaded=%v value=%q", s.cache.isLoaded(), s.current())
	}
	if got := loads.Load(); got != 2 {
		t.Fatalf("retry should load again, got %d", got)
	}
}

func TestExchangeInfoCache_ConcurrentRefreshCoalesces(t *testing.T) {
	s := &testExchangeInfoSnapshot{}
	var loads atomic.Int32
	if err := s.cache.ensureLoaded(s.loadValue("old", nil, nil, nil, &loads)); err != nil {
		t.Fatalf("first load failed: %v", err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	load := s.loadValue("new", started, release, nil, &loads)

	var ready sync.WaitGroup
	ready.Add(1)
	start := make(chan struct{})
	var done sync.WaitGroup
	done.Add(8)
	errCh := make(chan error, 8)
	go func() {
		defer done.Done()
		ready.Done()
		<-start
		errCh <- s.cache.refresh(load)
	}()
	ready.Wait()
	close(start)
	<-started
	for i := 1; i < 8; i++ {
		go func() {
			defer done.Done()
			errCh <- s.cache.refresh(load)
		}()
	}
	waitCacheInflight(t, &s.cache, 8)
	close(release)
	done.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatalf("refresh failed: %v", err)
		}
	}
	if got := loads.Load(); got != 2 {
		t.Fatalf("concurrent refresh should coalesce to one extra load, got %d", got)
	}
	if s.current() != "new" {
		t.Fatalf("snapshot=%q want new", s.current())
	}
}

func TestExchangeInfoCache_EnsureLoadedDoesNotWaitForRefresh(t *testing.T) {
	s := &testExchangeInfoSnapshot{}
	var loads atomic.Int32
	if err := s.cache.ensureLoaded(s.loadValue("old", nil, nil, nil, &loads)); err != nil {
		t.Fatalf("first load failed: %v", err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	refreshDone := make(chan error, 1)
	go func() {
		refreshDone <- s.cache.refresh(s.loadValue("new", started, release, nil, &loads))
	}()
	<-started

	done := make(chan error, 1)
	go func() {
		done <- s.cache.ensureLoaded(s.loadValue("blocked", nil, nil, nil, &loads))
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("ensureLoaded during refresh failed: %v", err)
		}
	case <-refreshDone:
		t.Fatal("ensureLoaded should not wait for in-flight refresh")
	}
	if s.current() != "old" {
		t.Fatalf("ensureLoaded during refresh must read old snapshot, got %q", s.current())
	}

	close(release)
	if err := <-refreshDone; err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
}
