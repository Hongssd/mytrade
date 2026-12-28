package mytrade

import (
	"sync"
	"sync/atomic"
	"testing"
)

type stubExchangeInfo struct {
	ExchangeBase
	refreshN atomic.Int32
}

func (s *stubExchangeInfo) GetSymbolInfo(string, string) (TradeSymbolInfo, error) {
	return &binanceSymbolInfo{symbolInfo: symbolInfo{symbolInfoStruct: symbolInfoStruct{Symbol: "BTCUSDT"}}}, nil
}

func (s *stubExchangeInfo) GetAllSymbolInfo(string) ([]TradeSymbolInfo, error) {
	info, err := s.GetSymbolInfo("", "")
	if err != nil {
		return nil, err
	}
	return []TradeSymbolInfo{info}, nil
}

func (s *stubExchangeInfo) Refresh() error {
	s.refreshN.Add(1)
	return nil
}

func TestGetTradeExchangeInfo_SameInstanceUnderConcurrency(t *testing.T) {
	m := NewExchangeManager()
	const n = 32
	got := make([]TradeExchangeInfo, n)
	var ready sync.WaitGroup
	ready.Add(n)
	start := make(chan struct{})
	var done sync.WaitGroup
	done.Add(n)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer done.Done()
			ready.Done()
			<-start
			info, err := m.getTradeExchangeInfo(BINANCE_NAME.String())
			if err != nil {
				t.Errorf("getTradeExchangeInfo failed: %v", err)
				return
			}
			got[i] = info
		}(i)
	}
	ready.Wait()
	close(start)
	done.Wait()
	if got[0] == nil {
		t.Fatal("expected exchange info instance")
	}
	for i := 1; i < n; i++ {
		if got[i] != got[0] {
			t.Fatalf("concurrent getTradeExchangeInfo returned different instances")
		}
	}
}

func TestRefreshExchangeInfo_UsesCachedInstance(t *testing.T) {
	m := NewExchangeManager()
	stub := &stubExchangeInfo{}
	m.ExchangeInfoMap.Store(BINANCE_NAME.String(), stub)
	if err := m.RefreshExchangeInfo(BINANCE_NAME.String()); err != nil {
		t.Fatalf("RefreshExchangeInfo failed: %v", err)
	}
	if got := stub.refreshN.Load(); got != 1 {
		t.Fatalf("Refresh called %d times, want 1", got)
	}
}

func TestExchangeManager_GetSymbolInfoAndGetAllSymbolInfo(t *testing.T) {
	m := NewExchangeManager()
	stub := &stubExchangeInfo{}
	m.ExchangeInfoMap.Store(BINANCE_NAME.String(), stub)

	got, err := m.GetSymbolInfo(BINANCE_NAME.String(), BN_AC_SPOT.String(), "BTCUSDT")
	if err != nil {
		t.Fatalf("GetSymbolInfo failed: %v", err)
	}
	if got.Symbol() != "BTCUSDT" {
		t.Fatalf("symbol=%s", got.Symbol())
	}
	all, err := m.GetAllSymbolInfo(BINANCE_NAME.String(), BN_AC_SPOT.String())
	if err != nil {
		t.Fatalf("GetAllSymbolInfo failed: %v", err)
	}
	if len(all) != 1 || all[0].Symbol() != "BTCUSDT" {
		t.Fatalf("GetAllSymbolInfo=%v", all)
	}
	if _, err := m.GetSymbolInfo("NOT_EXISTS", BN_AC_SPOT.String(), "BTCUSDT"); err == nil {
		t.Fatal("unsupported exchange GetSymbolInfo should fail")
	}
	if _, err := m.GetAllSymbolInfo("NOT_EXISTS", BN_AC_SPOT.String()); err == nil {
		t.Fatal("unsupported exchange GetAllSymbolInfo should fail")
	}
}

func TestMySyncMap_LoadOrStore(t *testing.T) {
	m := NewMySyncMap[string, int]()
	actual, loaded := m.LoadOrStore("k", 1)
	if loaded || actual != 1 {
		t.Fatalf("first LoadOrStore actual=%d loaded=%v", actual, loaded)
	}
	actual, loaded = m.LoadOrStore("k", 2)
	if !loaded || actual != 1 {
		t.Fatalf("second LoadOrStore actual=%d loaded=%v", actual, loaded)
	}
}
