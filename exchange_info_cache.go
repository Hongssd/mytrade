package mytrade

import (
	"sync"
	"sync/atomic"

	"golang.org/x/sync/singleflight"
)

// exchangeInfoCache serializes exchange-info reloads and keeps the previous
// snapshot readable until a new snapshot is published.
type exchangeInfoCache struct {
	mu     sync.RWMutex
	loaded atomic.Bool
	// inflight is test-only observation state. It counts callers waiting
	// on the current load so tests can wait until concurrent
	// Refresh/ensureLoaded calls have joined. Production logic does not
	// read this field.
	inflight atomic.Int32
	flight   singleflight.Group
}

func (c *exchangeInfoCache) isLoaded() bool {
	return c.loaded.Load()
}

func (c *exchangeInfoCache) ensureLoaded(load func() error) error {
	if c.loaded.Load() {
		return nil
	}
	return c.joinLoad(func() error {
		return c.loadIfNeeded(load)
	})
}

func (c *exchangeInfoCache) loadIfNeeded(load func() error) error {
	// Another first load may have published while this caller waited
	// to enter singleflight. Refresh still uses joinLoad(load) directly.
	if c.loaded.Load() {
		return nil
	}
	return load()
}

func (c *exchangeInfoCache) refresh(load func() error) error {
	return c.joinLoad(load)
}

func (c *exchangeInfoCache) joinLoad(load func() error) error {
	c.inflight.Add(1)
	defer c.inflight.Add(-1)
	_, err, _ := c.flight.Do("exchangeInfo", func() (any, error) {
		return nil, load()
	})
	return err
}

func (c *exchangeInfoCache) snapshot(fn func()) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	fn()
}

func (c *exchangeInfoCache) publish(apply func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	apply()
	c.loaded.Store(true)
}

func requireExchangeInfoResult[T any](res *T, err error) (*T, error) {
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, ErrorExchangeInfoResponseNil
	}
	return res, nil
}

func collectSymbolInfos[T any](symbolMap *MySyncMap[string, T], convert func(symbol string, value T) (TradeSymbolInfo, error)) ([]TradeSymbolInfo, error) {
	if symbolMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	var symbolInfoList []TradeSymbolInfo
	var convertErr error
	symbolMap.Range(func(symbol string, value T) bool {
		info, err := convert(symbol, value)
		if err != nil {
			convertErr = err
			return false
		}
		symbolInfoList = append(symbolInfoList, info)
		return true
	})
	if convertErr != nil {
		return nil, convertErr
	}
	return symbolInfoList, nil
}
