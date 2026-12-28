package mytrade

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Hongssd/myasterapi"
	"github.com/Hongssd/mybinanceapi"
	"github.com/Hongssd/mybitgetapi"
	"github.com/Hongssd/mybybitapi"
	"github.com/Hongssd/mygateapi"
	"github.com/Hongssd/myokxapi"
	"github.com/Hongssd/mysunxapi"
	"github.com/Hongssd/myxcoinapi"
	"github.com/shopspring/decimal"
)

func publishBinanceMaps(info *BinanceExchangeInfo, spot, future, swap bool) {
	spotMap := GetPointer(NewMySyncMap[string, *mybinanceapi.SpotExchangeInfoResSymbol]())
	futureMap := GetPointer(NewMySyncMap[string, *mybinanceapi.FutureExchangeInfoResSymbol]())
	swapMap := GetPointer(NewMySyncMap[string, *mybinanceapi.SwapExchangeInfoResSymbol]())
	if spot {
		spotMap.Store("BTCUSDT", &mybinanceapi.SpotExchangeInfoResSymbol{
			Symbol:     "BTCUSDT",
			Status:     "TRADING",
			BaseAsset:  "BTC",
			QuoteAsset: "USDT",
			Filters: []map[string]interface{}{
				{"filterType": "PRICE_FILTER", "tickSize": "0.01", "minPrice": "0.01", "maxPrice": "1000000"},
				{"filterType": "LOT_SIZE", "stepSize": "0.001", "minQty": "0.001", "maxQty": "100"},
				{"filterType": "MARKET_LOT_SIZE", "maxQty": "50"},
				{"filterType": "MAX_NUM_ORDERS", "maxNumOrders": float64(200)},
				{"filterType": "NOTIONAL", "minNotional": "5"},
			},
		})
	}
	info.cache.publish(func() {
		info.spotSymbolMap = spotMap
		info.futureSymbolMap = futureMap
		info.swapSymbolMap = swapMap
	})
}

func TestCollectSymbolInfos_PropagatesConvertError(t *testing.T) {
	symbolMap := GetPointer(NewMySyncMap[string, string]())
	symbolMap.Store("A", "A")
	symbolMap.Store("B", "B")
	wantErr := errors.New("convert failed")
	_, err := collectSymbolInfos(symbolMap, func(symbol string, _ string) (TradeSymbolInfo, error) {
		if symbol == "B" {
			return nil, wantErr
		}
		return &binanceSymbolInfo{}, nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("collectSymbolInfos error=%v want %v", err, wantErr)
	}
}

func TestCollectSymbolInfos_NilMap(t *testing.T) {
	_, err := collectSymbolInfos[string](nil, func(string, string) (TradeSymbolInfo, error) {
		return nil, nil
	})
	if !errors.Is(err, ErrorExchangeInfoNotReady) {
		t.Fatalf("nil map error=%v want %v", err, ErrorExchangeInfoNotReady)
	}
}

func TestBinanceExchangeInfo_ReadPublishedSnapshot(t *testing.T) {
	info := &BinanceExchangeInfo{}
	publishBinanceMaps(info, true, false, false)

	got, err := info.GetSymbolInfo(BN_AC_SPOT.String(), "BTCUSDT")
	if err != nil {
		t.Fatalf("GetSymbolInfo failed: %v", err)
	}
	if got.Symbol() != "BTCUSDT" || got.BaseCoin() != "BTC" {
		t.Fatalf("unexpected symbol info: %s %s", got.Symbol(), got.BaseCoin())
	}

	all, err := info.GetAllSymbolInfo(BN_AC_SPOT.String())
	if err != nil {
		t.Fatalf("GetAllSymbolInfo failed: %v", err)
	}
	if len(all) != 1 || all[0].Symbol() != "BTCUSDT" {
		t.Fatalf("GetAllSymbolInfo=%v", all)
	}

	if _, err := info.GetSymbolInfo(BN_AC_SPOT.String(), "MISSING"); !errors.Is(err, ErrorSymbolNotFound) {
		t.Fatalf("missing symbol error=%v", err)
	}
	if _, err := info.GetAllSymbolInfo("BAD"); !errors.Is(err, ErrorAccountType) {
		t.Fatalf("bad account type error=%v", err)
	}
}

func TestExchangeInfo_NilSnapshotReturnsNotReady(t *testing.T) {
	info := &BinanceExchangeInfo{}
	info.cache.publish(func() {})
	if _, err := info.GetSymbolInfo(BN_AC_SPOT.String(), "BTCUSDT"); !errors.Is(err, ErrorExchangeInfoNotReady) {
		t.Fatalf("GetSymbolInfo error=%v want %v", err, ErrorExchangeInfoNotReady)
	}
	if _, err := info.GetAllSymbolInfo(BN_AC_SPOT.String()); !errors.Is(err, ErrorExchangeInfoNotReady) {
		t.Fatalf("GetAllSymbolInfo error=%v want %v", err, ErrorExchangeInfoNotReady)
	}
}

func TestOkxExchangeInfo_GetAllSymbolInfoUsesOneSnapshot(t *testing.T) {
	info := &OkxExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
	swap := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
	futures := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
	spot.Store("BTC-USDT", &myokxapi.PublicRestPublicInstrumentsResRow{
		InstId: "BTC-USDT", InstType: "SPOT", BaseCcy: "BTC", QuoteCcy: "USDT",
		TickSz: "0.1", LotSz: "0.001", MinSz: "0.001", MaxLmtSz: "100", State: "live",
	})
	spot.Store("ETH-USDT", &myokxapi.PublicRestPublicInstrumentsResRow{
		InstId: "ETH-USDT", InstType: "SPOT", BaseCcy: "ETH", QuoteCcy: "USDT",
		TickSz: "0.01", LotSz: "0.001", MinSz: "0.001", MaxLmtSz: "100", State: "live",
	})
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.swapSymbolMap = swap
		info.futuresSymbolMap = futures
	})

	all, err := info.GetAllSymbolInfo(OKX_AC_SPOT.String())
	if err != nil {
		t.Fatalf("GetAllSymbolInfo failed: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("GetAllSymbolInfo len=%d want 2", len(all))
	}
	got, err := info.GetSymbolInfo(OKX_AC_SPOT.String(), "BTC-USDT")
	if err != nil {
		t.Fatalf("GetSymbolInfo failed: %v", err)
	}
	if got.Symbol() != "BTC-USDT" {
		t.Fatalf("symbol=%s", got.Symbol())
	}
}

func TestGateExchangeInfo_ReadPublishedSnapshot(t *testing.T) {
	info := &GateExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *mygateapi.PublicRestSpotCurrencyPairCommon]())
	futures := GetPointer(NewMySyncMap[string, *mygateapi.ContractCommon]())
	delivery := GetPointer(NewMySyncMap[string, *mygateapi.DeliveryContractCommon]())
	leverage := GetPointer(NewMySyncMap[string, decimal.Decimal]())
	spot.Store("BTC_USDT", &mygateapi.PublicRestSpotCurrencyPairCommon{
		ID: "BTC_USDT", Base: "BTC", Quote: "USDT", Precision: 2, AmountPrecision: 4, TradeStatus: "tradable",
	})
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.futuresSymbolMap = futures
		info.deliverySymbolMap = delivery
		info.spotIsolatedMarginLeverage = leverage
	})
	got, err := info.GetSymbolInfo(GATE_ACCOUNT_TYPE_SPOT.String(), "BTC_USDT")
	if err != nil {
		t.Fatalf("GetSymbolInfo failed: %v", err)
	}
	if got.Symbol() != "BTC_USDT" {
		t.Fatalf("symbol=%s", got.Symbol())
	}
}

func TestGateExchangeInfo_GetAllSymbolInfoReturnsConvertError(t *testing.T) {
	info := &GateExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *mygateapi.PublicRestSpotCurrencyPairCommon]())
	futures := GetPointer(NewMySyncMap[string, *mygateapi.ContractCommon]())
	delivery := GetPointer(NewMySyncMap[string, *mygateapi.DeliveryContractCommon]())
	leverage := GetPointer(NewMySyncMap[string, decimal.Decimal]())
	futures.Store("BAD", &mygateapi.ContractCommon{Name: "BAD"})
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.futuresSymbolMap = futures
		info.deliverySymbolMap = delivery
		info.spotIsolatedMarginLeverage = leverage
	})

	_, err := info.GetAllSymbolInfo(GATE_ACCOUNT_TYPE_FUTURES.String())
	if !errors.Is(err, ErrorSymbolNotFound) {
		t.Fatalf("GetAllSymbolInfo error=%v want %v", err, ErrorSymbolNotFound)
	}
}

func TestBybitExchangeInfo_ReadPublishedSnapshot(t *testing.T) {
	info := &BybitExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
	linear := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
	inverse := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
	row := &mybybitapi.InstrumentsInfoResRow{Symbol: "BTCUSDT", BaseCoin: "BTC", QuoteCoin: "USDT", Status: "Trading"}
	row.PriceFilter.TickSize = "0.01"
	row.LotSizeFilter.BasePrecision = "0.001"
	row.LotSizeFilter.MinOrderQty = "0.001"
	row.LotSizeFilter.MaxOrderQty = "10"
	spot.Store("BTCUSDT", row)
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.linearSymbolMap = linear
		info.inverseSymbolMap = inverse
	})

	all, err := info.GetAllSymbolInfo(BYBIT_AC_SPOT.String())
	if err != nil {
		t.Fatalf("GetAllSymbolInfo failed: %v", err)
	}
	if len(all) != 1 || all[0].Symbol() != "BTCUSDT" {
		t.Fatalf("GetAllSymbolInfo=%v", all)
	}
	got, err := info.GetSymbolInfo(BYBIT_AC_SPOT.String(), "BTCUSDT")
	if err != nil {
		t.Fatalf("GetSymbolInfo failed: %v", err)
	}
	if got.Symbol() != "BTCUSDT" {
		t.Fatalf("symbol=%s", got.Symbol())
	}
}

func TestBitgetExchangeInfo_ReadPublishedSnapshot(t *testing.T) {
	info := &BitgetExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]())
	margin := GetPointer(NewMySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]())
	usdt := GetPointer(NewMySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]())
	coin := GetPointer(NewMySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]())
	usdc := GetPointer(NewMySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]())
	spotInfo := GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	marginInfo := GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	usdtInfo := GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	coinInfo := GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	usdcInfo := GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	spot.Store("BTCUSDT", &mybitgetapi.PublicRestUtaMarketInstrumentsResRow{
		Symbol: "BTCUSDT", BaseCoin: "BTC", QuoteCoin: "USDT", Status: "online",
		PricePrecision: "2", QuantityPrecision: "4", Category: BITGET_AC_SPOT,
		MaxCrossedLeverage: "1", MaxIsolatedLeverage: "1",
	})
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.marginSymbolMap = margin
		info.usdtFuturesSymbolMap = usdt
		info.coinFuturesSymbolMap = coin
		info.usdcFuturesSymbolMap = usdc
		info.spotExchangeInfoMap = spotInfo
		info.marginExchangeInfoMap = marginInfo
		info.usdtFuturesExchangeInfoMap = usdtInfo
		info.coinFuturesExchangeInfoMap = coinInfo
		info.usdcFuturesExchangeInfoMap = usdcInfo
	})

	got, err := info.GetSymbolInfo(BITGET_AC_SPOT, "BTCUSDT")
	if err != nil {
		t.Fatalf("GetSymbolInfo failed: %v", err)
	}
	if got.Symbol() != "BTCUSDT" {
		t.Fatalf("symbol=%s", got.Symbol())
	}
	all, err := info.GetAllSymbolInfo(BITGET_AC_SPOT)
	if err != nil {
		t.Fatalf("GetAllSymbolInfo failed: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("GetAllSymbolInfo len=%d want 1", len(all))
	}
	for _, accountType := range []string{BITGET_AC_MARGIN, BITGET_AC_USDT_FUTURES, BITGET_AC_COIN_FUTURES, BITGET_AC_USDC_FUTURES} {
		gotAll, err := info.GetAllSymbolInfo(accountType)
		if err != nil {
			t.Fatalf("GetAllSymbolInfo(%s) failed: %v", accountType, err)
		}
		if len(gotAll) != 0 {
			t.Fatalf("GetAllSymbolInfo(%s) len=%d want 0", accountType, len(gotAll))
		}
	}
	if _, err := info.GetSymbolInfo("BAD", "BTCUSDT"); !errors.Is(err, ErrorAccountType) {
		t.Fatalf("bad account type error=%v", err)
	}
}

func TestXcoinExchangeInfo_ReadPublishedSnapshot(t *testing.T) {
	info := &XcoinExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *myxcoinapi.PublicRestPublicSymbolsResRow]())
	perp := GetPointer(NewMySyncMap[string, *myxcoinapi.PublicRestPublicSymbolsResRow]())
	futures := GetPointer(NewMySyncMap[string, *myxcoinapi.PublicRestPublicSymbolsResRow]())
	spot.Store("BTC-USDT", &myxcoinapi.PublicRestPublicSymbolsResRow{
		Symbol: "BTC-USDT", BaseCurrency: "BTC", QuoteCurrency: "USDT",
		BusinessType: XCOIN_ACCOUNT_TYPE_SPOT.String(), Status: "trading",
		TickSize: "0.01", QuantityPrecision: "4",
	})
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.linearPerpetualSymbolMap = perp
		info.linearFuturesSymbolMap = futures
	})

	all, err := info.GetAllSymbolInfo(XCOIN_ACCOUNT_TYPE_SPOT.String())
	if err != nil {
		t.Fatalf("GetAllSymbolInfo failed: %v", err)
	}
	if len(all) != 1 || all[0].Symbol() != "BTC-USDT" {
		t.Fatalf("GetAllSymbolInfo=%v", all)
	}
	got, err := info.GetSymbolInfo(XCOIN_ACCOUNT_TYPE_SPOT.String(), "BTC-USDT")
	if err != nil {
		t.Fatalf("GetSymbolInfo failed: %v", err)
	}
	if got.Symbol() != "BTC-USDT" {
		t.Fatalf("symbol=%s", got.Symbol())
	}
}

func TestAsterExchangeInfo_ReadPublishedSnapshot(t *testing.T) {
	info := &AsterExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *myasterapi.SpotExchangeInfoResSymbol]())
	future := GetPointer(NewMySyncMap[string, *myasterapi.FutureExchangeInfoResSymbol]())
	spot.Store("BTCUSDT", &myasterapi.SpotExchangeInfoResSymbol{
		Symbol: "BTCUSDT", Status: "TRADING", BaseAsset: "BTC", QuoteAsset: "USDT",
		Filters: []map[string]interface{}{
			{"filterType": "PRICE_FILTER", "tickSize": "0.01", "minPrice": "0.01", "maxPrice": "1000000"},
			{"filterType": "LOT_SIZE", "stepSize": "0.001", "minQty": "0.001", "maxQty": "100"},
			{"filterType": "MARKET_LOT_SIZE", "maxQty": "50"},
			{"filterType": "MAX_NUM_ORDERS", "limit": float64(200)},
			{"filterType": "NOTIONAL", "minNotional": "5"},
		},
	})
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.futureSymbolMap = future
	})

	all, err := info.GetAllSymbolInfo(ASTER_AC_SPOT.String())
	if err != nil {
		t.Fatalf("GetAllSymbolInfo failed: %v", err)
	}
	if len(all) != 1 || all[0].Symbol() != "BTCUSDT" {
		t.Fatalf("GetAllSymbolInfo=%v", all)
	}
	got, err := info.GetSymbolInfo(ASTER_AC_SPOT.String(), "BTCUSDT")
	if err != nil {
		t.Fatalf("GetSymbolInfo failed: %v", err)
	}
	if got.Symbol() != "BTCUSDT" {
		t.Fatalf("symbol=%s", got.Symbol())
	}
}

func TestSunxExchangeInfo_ReadPublishedSnapshot(t *testing.T) {
	info := &SunxExchangeInfo{}
	swap := GetPointer(NewMySyncMap[string, *sunxContractInfo]())
	swap.Store("BTC-USDT", &sunxContractInfo{
		MinLeverage: "1",
		MaxLeverage: "50",
		MinVolume:   "1",
		MaxVolume:   "1000",
	})
	info.cache.publish(func() {
		info.swapSymbolMap = swap
	})

	got, err := info.GetSymbolInfo(SUNX_ACCOUNT_TYPE_SWAP.String(), "BTC-USDT")
	if err != nil {
		t.Fatalf("GetSymbolInfo failed: %v", err)
	}
	if got.Symbol() != "BTC-USDT" {
		t.Fatalf("symbol=%s", got.Symbol())
	}
	all, err := info.GetAllSymbolInfo(SUNX_ACCOUNT_TYPE_SWAP.String())
	if err != nil {
		t.Fatalf("GetAllSymbolInfo failed: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("GetAllSymbolInfo len=%d want 1", len(all))
	}
}

func TestRequireExchangeInfoResult(t *testing.T) {
	wantErr := errors.New("request failed")
	if _, err := requireExchangeInfoResult[int](nil, wantErr); !errors.Is(err, wantErr) {
		t.Fatalf("error passthrough=%v want %v", err, wantErr)
	}
	if _, err := requireExchangeInfoResult[int](nil, nil); !errors.Is(err, ErrorExchangeInfoResponseNil) {
		t.Fatalf("nil response error=%v want %v", err, ErrorExchangeInfoResponseNil)
	}
	got, err := requireExchangeInfoResult(GetPointer(7), nil)
	if err != nil || got == nil || *got != 7 {
		t.Fatalf("valid response got=%v err=%v", got, err)
	}
}

func TestParseGateMarginLeverage(t *testing.T) {
	got, err := parseGateMarginLeverage("BTC_USDT", " 5 ")
	if err != nil {
		t.Fatalf("parseGateMarginLeverage failed: %v", err)
	}
	if !got.Equal(decimal.RequireFromString("5")) {
		t.Fatalf("leverage=%s want 5", got.String())
	}
	if _, err := parseGateMarginLeverage("BTC_USDT", ""); err == nil {
		t.Fatal("empty leverage should fail")
	}
	if _, err := parseGateMarginLeverage("BTC_USDT", "bad"); err == nil {
		t.Fatal("invalid leverage should fail")
	}
}

func TestBitgetMarginLeverage(t *testing.T) {
	maxLeverage, minLeverage, err := bitgetMarginLeverage("5", "3")
	if err != nil {
		t.Fatalf("bitgetMarginLeverage failed: %v", err)
	}
	if maxLeverage != "3" || minLeverage != "0" {
		t.Fatalf("got %s/%s want 3/0", maxLeverage, minLeverage)
	}
	maxLeverage, minLeverage, err = bitgetMarginLeverage("2", "4")
	if err != nil {
		t.Fatalf("bitgetMarginLeverage failed: %v", err)
	}
	if maxLeverage != "2" || minLeverage != "0" {
		t.Fatalf("got %s/%s want 2/0", maxLeverage, minLeverage)
	}
	if _, _, err := bitgetMarginLeverage("", "3"); err == nil {
		t.Fatal("empty crossed leverage should fail")
	}
	if _, _, err := bitgetMarginLeverage("5", "bad"); err == nil {
		t.Fatal("invalid isolated leverage should fail")
	}
}

func TestSunxFillSwapSymbolMap_RetriesThenSkips(t *testing.T) {
	rows := []mysunxapi.PublicRestPublicContractInfoResRow{
		{ContractCode: "BTC-USDT"},
		{ContractCode: "ETH-USDT"},
	}
	attempts := map[string]int{}
	dst := GetPointer(NewMySyncMap[string, *sunxContractInfo]())
	skipped := sunxFillSwapSymbolMap(dst, rows, func(contractCode string) (string, string, string, error) {
		attempts[contractCode]++
		if contractCode == "ETH-USDT" {
			return "", "", "", errors.New("risk limit failed")
		}
		if attempts[contractCode] < 2 {
			return "", "", "", errors.New("temporary failure")
		}
		return "50", "1", "1000", nil
	})
	if len(skipped) != 1 || skipped[0] != "ETH-USDT" {
		t.Fatalf("skipped=%v want [ETH-USDT]", skipped)
	}
	if attempts["BTC-USDT"] != 2 {
		t.Fatalf("BTC attempts=%d want 2", attempts["BTC-USDT"])
	}
	if attempts["ETH-USDT"] != sunxRiskLimitFetchAttempts {
		t.Fatalf("ETH attempts=%d want %d", attempts["ETH-USDT"], sunxRiskLimitFetchAttempts)
	}
	got, ok := dst.Load("BTC-USDT")
	if !ok || got == nil || got.MaxLeverage != "50" {
		t.Fatalf("BTC contract=%v ok=%v", got, ok)
	}
	if _, ok := dst.Load("ETH-USDT"); ok {
		t.Fatal("failed contract should stay skipped")
	}
}

func TestSunxMergeSkippedContracts_KeepsOldSnapshot(t *testing.T) {
	dst := GetPointer(NewMySyncMap[string, *sunxContractInfo]())
	old := GetPointer(NewMySyncMap[string, *sunxContractInfo]())
	dst.Store("BTC-USDT", &sunxContractInfo{MaxLeverage: "75"})
	old.Store("BTC-USDT", &sunxContractInfo{MaxLeverage: "50"})
	old.Store("ETH-USDT", &sunxContractInfo{MaxLeverage: "20"})
	old.Store("NIL-USDT", nil)

	sunxMergeSkippedContracts(dst, old, []string{"BTC-USDT", "ETH-USDT", "NIL-USDT", "NEW-USDT"})
	btc, _ := dst.Load("BTC-USDT")
	if btc == nil || btc.MaxLeverage != "75" {
		t.Fatalf("fresh BTC should not be overwritten, got=%v", btc)
	}
	eth, ok := dst.Load("ETH-USDT")
	if !ok || eth == nil || eth.MaxLeverage != "20" {
		t.Fatalf("skipped ETH should keep old snapshot, got=%v ok=%v", eth, ok)
	}
	if _, ok := dst.Load("NIL-USDT"); ok {
		t.Fatal("nil old contract should not be merged")
	}
	if _, ok := dst.Load("NEW-USDT"); ok {
		t.Fatal("unknown skipped contract should stay missing")
	}

	sunxMergeSkippedContracts(nil, old, []string{"ETH-USDT"})
	sunxMergeSkippedContracts(dst, nil, []string{"ETH-USDT"})
}

type failingExchangeInfo struct {
	ExchangeBase
	refreshN atomic.Int32
}

func (s *failingExchangeInfo) GetSymbolInfo(string, string) (TradeSymbolInfo, error) {
	return nil, nil
}
func (s *failingExchangeInfo) GetAllSymbolInfo(string) ([]TradeSymbolInfo, error) {
	return nil, nil
}
func (s *failingExchangeInfo) Refresh() error {
	s.refreshN.Add(1)
	return errors.New("refresh failed")
}

func TestRefreshExchangeInfo_ReturnsErrorAfterRetries(t *testing.T) {
	old := exchangeInfoRefreshRetryInterval
	exchangeInfoRefreshRetryInterval = 0
	defer func() { exchangeInfoRefreshRetryInterval = old }()

	m := NewExchangeManager()
	stub := &failingExchangeInfo{}
	m.ExchangeInfoMap.Store(BINANCE_NAME.String(), stub)
	err := m.RefreshExchangeInfo(BINANCE_NAME.String())
	if err == nil {
		t.Fatal("RefreshExchangeInfo should return the final refresh error")
	}
	if got := stub.refreshN.Load(); got != 6 {
		t.Fatalf("Refresh called %d times, want 6", got)
	}
}

func TestExchangeInfoCache_RefreshJoinsInFlightFirstLoad(t *testing.T) {
	s := &testExchangeInfoSnapshot{}
	var loads atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	load := s.loadValue("v1", started, release, nil, &loads)

	firstDone := make(chan error, 1)
	go func() { firstDone <- s.cache.ensureLoaded(load) }()
	<-started

	refreshDone := make(chan error, 1)
	go func() { refreshDone <- s.cache.refresh(load) }()
	waitCacheInflight(t, &s.cache, 2)
	close(release)

	if err := <-firstDone; err != nil {
		t.Fatalf("ensureLoaded failed: %v", err)
	}
	if err := <-refreshDone; err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if got := loads.Load(); got != 1 {
		t.Fatalf("refresh should join in-flight first load, got %d", got)
	}
}

func TestExchangeInfoCache_PublishUnlocksAfterPanic(t *testing.T) {
	s := &testExchangeInfoSnapshot{}
	defer func() {
		if recover() == nil {
			t.Fatal("expected publish panic")
		}
		done := make(chan struct{})
		go func() {
			s.cache.snapshot(func() {})
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("snapshot blocked after publish panic")
		}
	}()
	s.cache.publish(func() {
		panic("boom")
	})
}
