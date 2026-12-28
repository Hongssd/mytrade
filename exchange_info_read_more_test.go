package mytrade

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Hongssd/myasterapi"
	"github.com/Hongssd/mybinanceapi"
	"github.com/Hongssd/mybitgetapi"
	"github.com/Hongssd/mybybitapi"
	"github.com/Hongssd/mygateapi"
	"github.com/Hongssd/myokxapi"
	"github.com/Hongssd/myxcoinapi"
	"github.com/shopspring/decimal"
)

func binanceSpotFilters() []map[string]interface{} {
	return []map[string]interface{}{
		{"filterType": "PRICE_FILTER", "tickSize": "0.01", "minPrice": "0.01", "maxPrice": "1000000"},
		{"filterType": "LOT_SIZE", "stepSize": "0.001", "minQty": "0.001", "maxQty": "100"},
		{"filterType": "MARKET_LOT_SIZE", "maxQty": "50"},
		{"filterType": "MAX_NUM_ORDERS", "maxNumOrders": float64(200)},
		{"filterType": "NOTIONAL", "minNotional": "5"},
	}
}

func binanceContractFilters() []map[string]interface{} {
	return []map[string]interface{}{
		{"filterType": "PRICE_FILTER", "tickSize": "0.01", "minPrice": "0.01", "maxPrice": "1000000"},
		{"filterType": "LOT_SIZE", "stepSize": "0.001", "minQty": "0.001", "maxQty": "100"},
		{"filterType": "MARKET_LOT_SIZE", "maxQty": "50"},
		{"filterType": "MAX_NUM_ORDERS", "limit": float64(200)},
		{"filterType": "MIN_NOTIONAL", "notional": "5"},
	}
}

func asterSpotFilters() []map[string]interface{} {
	return []map[string]interface{}{
		{"filterType": "PRICE_FILTER", "tickSize": "0.01", "minPrice": "0.01", "maxPrice": "1000000"},
		{"filterType": "LOT_SIZE", "stepSize": "0.001", "minQty": "0.001", "maxQty": "100"},
		{"filterType": "MARKET_LOT_SIZE", "maxQty": "50"},
		{"filterType": "MAX_NUM_ORDERS", "limit": float64(200)},
		{"filterType": "NOTIONAL", "minNotional": "5"},
	}
}

func publishBinanceSpotSymbols(info *BinanceExchangeInfo, symbols ...string) {
	spotMap := GetPointer(NewMySyncMap[string, *mybinanceapi.SpotExchangeInfoResSymbol]())
	futureMap := GetPointer(NewMySyncMap[string, *mybinanceapi.FutureExchangeInfoResSymbol]())
	swapMap := GetPointer(NewMySyncMap[string, *mybinanceapi.SwapExchangeInfoResSymbol]())
	for _, symbol := range symbols {
		spotMap.Store(symbol, &mybinanceapi.SpotExchangeInfoResSymbol{
			Symbol: symbol, Status: "TRADING", BaseAsset: "BTC", QuoteAsset: "USDT",
			Filters: binanceSpotFilters(),
		})
	}
	info.cache.publish(func() {
		info.spotSymbolMap = spotMap
		info.futureSymbolMap = futureMap
		info.swapSymbolMap = swapMap
	})
}

func TestExchangeInfo_NilSnapshotReturnsNotReady_AllExchanges(t *testing.T) {
	t.Run("okx", func(t *testing.T) {
		info := &OkxExchangeInfo{}
		info.cache.publish(func() {})
		assertNotReady(t, info, OKX_AC_SPOT.String(), "BTC-USDT")
	})
	t.Run("bybit", func(t *testing.T) {
		info := &BybitExchangeInfo{}
		info.cache.publish(func() {})
		assertNotReady(t, info, BYBIT_AC_SPOT.String(), "BTCUSDT")
	})
	t.Run("gate", func(t *testing.T) {
		info := &GateExchangeInfo{}
		info.cache.publish(func() {})
		assertNotReady(t, info, GATE_ACCOUNT_TYPE_SPOT.String(), "BTC_USDT")
	})
	t.Run("bitget", func(t *testing.T) {
		info := &BitgetExchangeInfo{}
		info.cache.publish(func() {})
		assertNotReady(t, info, BITGET_AC_SPOT, "BTCUSDT")
	})
	t.Run("xcoin", func(t *testing.T) {
		info := &XcoinExchangeInfo{}
		info.cache.publish(func() {})
		assertNotReady(t, info, XCOIN_ACCOUNT_TYPE_SPOT.String(), "BTC-USDT")
	})
	t.Run("aster", func(t *testing.T) {
		info := &AsterExchangeInfo{}
		info.cache.publish(func() {})
		assertNotReady(t, info, ASTER_AC_SPOT.String(), "BTCUSDT")
	})
	t.Run("sunx", func(t *testing.T) {
		info := &SunxExchangeInfo{}
		info.cache.publish(func() {})
		assertNotReady(t, info, SUNX_ACCOUNT_TYPE_SWAP.String(), "BTC-USDT")
	})
}

func assertNotReady(t *testing.T, info TradeExchangeInfo, accountType, symbol string) {
	t.Helper()
	if _, err := info.GetSymbolInfo(accountType, symbol); !errors.Is(err, ErrorExchangeInfoNotReady) {
		t.Fatalf("GetSymbolInfo error=%v want %v", err, ErrorExchangeInfoNotReady)
	}
	if _, err := info.GetAllSymbolInfo(accountType); !errors.Is(err, ErrorExchangeInfoNotReady) {
		t.Fatalf("GetAllSymbolInfo error=%v want %v", err, ErrorExchangeInfoNotReady)
	}
}

func TestBinanceExchangeInfo_GetAllSymbolInfoDuringSnapshotSwitch(t *testing.T) {
	info := &BinanceExchangeInfo{}
	for i := 0; i < 40; i++ {
		publishBinanceSpotSymbols(info, "BTCUSDT", "ETHUSDT", "SOLUSDT")
		done := make(chan struct{})
		var all []TradeSymbolInfo
		var err error
		go func() {
			all, err = info.GetAllSymbolInfo(BN_AC_SPOT.String())
			close(done)
		}()
		publishBinanceSpotSymbols(info, "BTCUSDT")
		<-done
		if err != nil {
			t.Fatalf("GetAllSymbolInfo failed: %v", err)
		}
		if len(all) != 1 && len(all) != 3 {
			t.Fatalf("GetAllSymbolInfo returned partial list len=%d", len(all))
		}
	}
}

func TestBinanceExchangeInfo_AccountTypesAndMissingSymbol(t *testing.T) {
	info := &BinanceExchangeInfo{}
	spotMap := GetPointer(NewMySyncMap[string, *mybinanceapi.SpotExchangeInfoResSymbol]())
	futureMap := GetPointer(NewMySyncMap[string, *mybinanceapi.FutureExchangeInfoResSymbol]())
	swapMap := GetPointer(NewMySyncMap[string, *mybinanceapi.SwapExchangeInfoResSymbol]())
	spotMap.Store("BTCUSDT", &mybinanceapi.SpotExchangeInfoResSymbol{
		Symbol: "BTCUSDT", Status: "TRADING", BaseAsset: "BTC", QuoteAsset: "USDT", Filters: binanceSpotFilters(),
	})
	futureMap.Store("BTCUSDT_250328", &mybinanceapi.FutureExchangeInfoResSymbol{
		Symbol: "BTCUSDT_250328", Status: "TRADING", BaseAsset: "BTC", QuoteAsset: "USDT",
		ContractType: "CURRENT_QUARTER", Filters: binanceContractFilters(),
	})
	swapMap.Store("BTCUSD_PERP", &mybinanceapi.SwapExchangeInfoResSymbol{
		Symbol: "BTCUSD_PERP", ContractStatus: "TRADING", BaseAsset: "BTC", QuoteAsset: "USD",
		ContractType: "PERPETUAL", ContractSize: 100, Filters: binanceContractFilters(),
	})
	info.cache.publish(func() {
		info.spotSymbolMap = spotMap
		info.futureSymbolMap = futureMap
		info.swapSymbolMap = swapMap
	})

	cases := []struct {
		accountType string
		symbol      string
	}{
		{BN_AC_SPOT.String(), "BTCUSDT"},
		{BN_AC_FUTURE.String(), "BTCUSDT_250328"},
		{BN_AC_SWAP.String(), "BTCUSD_PERP"},
	}
	for _, tc := range cases {
		got, err := info.GetSymbolInfo(tc.accountType, tc.symbol)
		if err != nil {
			t.Fatalf("GetSymbolInfo(%s,%s) failed: %v", tc.accountType, tc.symbol, err)
		}
		if got.Symbol() != tc.symbol {
			t.Fatalf("symbol=%s want %s", got.Symbol(), tc.symbol)
		}
		all, err := info.GetAllSymbolInfo(tc.accountType)
		if err != nil {
			t.Fatalf("GetAllSymbolInfo(%s) failed: %v", tc.accountType, err)
		}
		if len(all) != 1 || all[0].Symbol() != tc.symbol {
			t.Fatalf("GetAllSymbolInfo(%s)=%v", tc.accountType, all)
		}
		if _, err := info.GetSymbolInfo(tc.accountType, "MISSING"); !errors.Is(err, ErrorSymbolNotFound) {
			t.Fatalf("missing %s error=%v", tc.accountType, err)
		}
	}
	if _, err := info.GetSymbolInfo("BAD", "BTCUSDT"); !errors.Is(err, ErrorAccountType) {
		t.Fatalf("bad account type error=%v", err)
	}
}

func TestBinanceExchangeInfo_NilSymbolValue(t *testing.T) {
	info := &BinanceExchangeInfo{}
	spotMap := GetPointer(NewMySyncMap[string, *mybinanceapi.SpotExchangeInfoResSymbol]())
	futureMap := GetPointer(NewMySyncMap[string, *mybinanceapi.FutureExchangeInfoResSymbol]())
	swapMap := GetPointer(NewMySyncMap[string, *mybinanceapi.SwapExchangeInfoResSymbol]())
	spotMap.Store("BTCUSDT", nil)
	info.cache.publish(func() {
		info.spotSymbolMap = spotMap
		info.futureSymbolMap = futureMap
		info.swapSymbolMap = swapMap
	})
	if _, err := info.GetSymbolInfo(BN_AC_SPOT.String(), "BTCUSDT"); !errors.Is(err, ErrorSymbolNotFound) {
		t.Fatalf("nil value error=%v", err)
	}
	if _, err := info.GetAllSymbolInfo(BN_AC_SPOT.String()); !errors.Is(err, ErrorSymbolNotFound) {
		t.Fatalf("GetAllSymbolInfo nil value error=%v", err)
	}
}

func TestOkxExchangeInfo_AccountTypesAndMissingSymbol(t *testing.T) {
	info := &OkxExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
	swap := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
	futures := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
	spot.Store("BTC-USDT", &myokxapi.PublicRestPublicInstrumentsResRow{
		InstId: "BTC-USDT", InstType: "SPOT", BaseCcy: "BTC", QuoteCcy: "USDT",
		TickSz: "0.1", LotSz: "0.001", MinSz: "0.001", MaxLmtSz: "100", MaxMktSz: "50", State: "live",
	})
	swap.Store("BTC-USDT-SWAP", &myokxapi.PublicRestPublicInstrumentsResRow{
		InstId: "BTC-USDT-SWAP", InstType: "SWAP", CtValCcy: "BTC", SettleCcy: "USDT",
		CtVal: "0.01", Lever: "50", CtType: "linear", TickSz: "0.1", LotSz: "1", MinSz: "1", MaxLmtSz: "100", State: "live",
	})
	futures.Store("BTC-USDT-250328", &myokxapi.PublicRestPublicInstrumentsResRow{
		InstId: "BTC-USDT-250328", InstType: "FUTURES", CtValCcy: "BTC", SettleCcy: "USDT",
		CtVal: "0.01", Lever: "20", CtType: "linear", TickSz: "0.1", LotSz: "1", MinSz: "1", MaxLmtSz: "100", State: "live",
	})
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.swapSymbolMap = swap
		info.futuresSymbolMap = futures
	})
	assertAccountReads(t, info, [][2]string{
		{OKX_AC_SPOT.String(), "BTC-USDT"},
		{OKX_AC_SWAP.String(), "BTC-USDT-SWAP"},
		{OKX_AC_FUTURES.String(), "BTC-USDT-250328"},
	})
}

func TestBybitExchangeInfo_AccountTypesAndMissingSymbol(t *testing.T) {
	info := &BybitExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
	linear := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
	inverse := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
	spotRow := &mybybitapi.InstrumentsInfoResRow{Symbol: "BTCUSDT", BaseCoin: "BTC", QuoteCoin: "USDT", Status: "Trading"}
	spotRow.PriceFilter.TickSize = "0.01"
	spotRow.PriceFilter.MinPrice = "0.01"
	spotRow.PriceFilter.MaxPrice = "1000000"
	spotRow.LotSizeFilter.BasePrecision = "0.001"
	spotRow.LotSizeFilter.MinOrderQty = "0.001"
	spotRow.LotSizeFilter.MaxOrderQty = "10"
	spotRow.LotSizeFilter.MaxMktOrderQty = "5"
	spotRow.LotSizeFilter.MinNotionalValue = "5"
	linearRow := &mybybitapi.InstrumentsInfoResRow{Symbol: "BTCUSDT", BaseCoin: "BTC", QuoteCoin: "USDT", Status: "Trading"}
	linearRow.ContractType = "LinearPerpetual"
	linearRow.PriceFilter.TickSize = "0.1"
	linearRow.LotSizeFilter.QtyStep = "0.001"
	linearRow.LotSizeFilter.MinOrderQty = "0.001"
	linearRow.LotSizeFilter.MaxOrderQty = "100"
	linearRow.LinearDetails.LeverageFilter.MaxLeverage = "50"
	linearRow.LinearDetails.LeverageFilter.MinLeverage = "1"
	linearRow.LinearDetails.LeverageFilter.LeverageStep = "0.01"
	inverseRow := &mybybitapi.InstrumentsInfoResRow{Symbol: "BTCUSD", BaseCoin: "BTC", QuoteCoin: "USD", Status: "Trading"}
	inverseRow.ContractType = "InversePerpetual"
	inverseRow.PriceFilter.TickSize = "0.5"
	inverseRow.LotSizeFilter.QtyStep = "1"
	inverseRow.LotSizeFilter.MinOrderQty = "1"
	inverseRow.LotSizeFilter.MaxOrderQty = "1000000"
	spot.Store("BTCUSDT", spotRow)
	linear.Store("BTCUSDT", linearRow)
	inverse.Store("BTCUSD", inverseRow)
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.linearSymbolMap = linear
		info.inverseSymbolMap = inverse
	})
	assertAccountReads(t, info, [][2]string{
		{BYBIT_AC_SPOT.String(), "BTCUSDT"},
		{BYBIT_AC_LINEAR.String(), "BTCUSDT"},
		{BYBIT_AC_INVERSE.String(), "BTCUSD"},
	})
}

func TestGateExchangeInfo_AccountTypesAndMissingSymbol(t *testing.T) {
	info := &GateExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *mygateapi.PublicRestSpotCurrencyPairCommon]())
	futures := GetPointer(NewMySyncMap[string, *mygateapi.ContractCommon]())
	delivery := GetPointer(NewMySyncMap[string, *mygateapi.DeliveryContractCommon]())
	leverage := GetPointer(NewMySyncMap[string, decimal.Decimal]())
	spot.Store("BTC_USDT", &mygateapi.PublicRestSpotCurrencyPairCommon{
		ID: "BTC_USDT", Base: "BTC", Quote: "USDT", Precision: 2, AmountPrecision: 4,
		MinBaseAmount: "0.001", MinQuoteAmount: "1", MaxBaseAmount: "100", TradeStatus: "tradable",
	})
	leverage.Store("BTC_USDT", decimal.RequireFromString("5"))
	futures.Store("BTC_USDT", &mygateapi.ContractCommon{
		Name: "BTC_USDT", Type: "direct", QuantoMultiplier: "0.0001",
		LeverageMin: "1", LeverageMax: "50", MarkPrice: "100", OrderPriceDeviate: "0.1",
		OrderPriceRound: "0.1", OrderSizeMin: 1, OrderSizeMax: 1000,
	})
	delivery.Store("BTC_USDT_250328", &mygateapi.DeliveryContractCommon{
		Name: "BTC_USDT_250328", Underlying: "BTC_USDT", Type: "direct", QuantoMultiplier: "0.0001",
		LeverageMin: "1", LeverageMax: "20", MarkPrice: "100", OrderPriceDeviate: "0.1",
		OrderPriceRound: "0.1", OrderSizeMin: 1, OrderSizeMax: 1000,
	})
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.futuresSymbolMap = futures
		info.deliverySymbolMap = delivery
		info.spotIsolatedMarginLeverage = leverage
	})
	assertAccountReads(t, info, [][2]string{
		{GATE_ACCOUNT_TYPE_SPOT.String(), "BTC_USDT"},
		{GATE_ACCOUNT_TYPE_FUTURES.String(), "BTC_USDT"},
		{GATE_ACCOUNT_TYPE_DELIVERY.String(), "BTC_USDT_250328"},
	})
}

func TestBitgetExchangeInfo_AccountTypesCacheHitAndNilRow(t *testing.T) {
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
	storeBitgetRow(spot, BITGET_AC_SPOT, "BTCUSDT")
	storeBitgetRow(margin, BITGET_AC_MARGIN, "BTCUSDT")
	storeBitgetRow(usdt, BITGET_AC_USDT_FUTURES, "BTCUSDT")
	storeBitgetRow(coin, BITGET_AC_COIN_FUTURES, "BTCUSD")
	storeBitgetRow(usdc, BITGET_AC_USDC_FUTURES, "BTCPERP")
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

	assertAccountReads(t, info, [][2]string{
		{BITGET_AC_SPOT, "BTCUSDT"},
		{BITGET_AC_MARGIN, "BTCUSDT"},
		{BITGET_AC_USDT_FUTURES, "BTCUSDT"},
		{BITGET_AC_COIN_FUTURES, "BTCUSD"},
		{BITGET_AC_USDC_FUTURES, "BTCPERP"},
	})
	first, err := info.GetSymbolInfo(BITGET_AC_SPOT, "BTCUSDT")
	if err != nil {
		t.Fatalf("first GetSymbolInfo failed: %v", err)
	}
	second, err := info.GetSymbolInfo(BITGET_AC_SPOT, "BTCUSDT")
	if err != nil {
		t.Fatalf("cached GetSymbolInfo failed: %v", err)
	}
	if first != second {
		t.Fatal("Bitget GetSymbolInfo should reuse cached conversion")
	}
	spot.Store("NILUSDT", nil)
	if _, err := info.GetSymbolInfo(BITGET_AC_SPOT, "NILUSDT"); !errors.Is(err, ErrorSymbolNotFound) {
		t.Fatalf("nil row GetSymbolInfo error=%v", err)
	}
	if _, err := info.GetAllSymbolInfo(BITGET_AC_SPOT); !errors.Is(err, ErrorSymbolNotFound) {
		t.Fatalf("nil row GetAllSymbolInfo error=%v", err)
	}
	if _, err := info.GetAllSymbolInfo("BAD"); !errors.Is(err, ErrorAccountType) {
		t.Fatalf("bad account type error=%v", err)
	}

	margin.Store("BADLEV", &mybitgetapi.PublicRestUtaMarketInstrumentsResRow{
		Symbol: "BADLEV", BaseCoin: "BTC", QuoteCoin: "USDT", Status: "online",
		PricePrecision: "2", QuantityPrecision: "4", Category: BITGET_AC_MARGIN,
		MaxCrossedLeverage: "", MaxIsolatedLeverage: "3",
	})
	if _, err := info.GetSymbolInfo(BITGET_AC_MARGIN, "BADLEV"); err == nil {
		t.Fatal("invalid margin leverage should fail GetSymbolInfo")
	}
	if _, err := info.GetAllSymbolInfo(BITGET_AC_MARGIN); err == nil {
		t.Fatal("invalid margin leverage should fail GetAllSymbolInfo")
	}
	marginInfoCached, _ := marginInfo.Load("BADLEV")
	if marginInfoCached != nil {
		t.Fatal("failed conversion must not be cached")
	}
}

func storeBitgetRow(target *MySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow], category, symbol string) {
	target.Store(symbol, &mybitgetapi.PublicRestUtaMarketInstrumentsResRow{
		Symbol: symbol, BaseCoin: "BTC", QuoteCoin: "USDT", Status: "online",
		PricePrecision: "2", QuantityPrecision: "4", Category: category,
		MaxCrossedLeverage: "5", MaxIsolatedLeverage: "3", MaxLeverage: "20", MinLeverage: "1",
		MinOrderQty: "0.001", MinOrderAmount: "5", MaxOrderQty: "100", MaxMarketOrderQty: "50",
	})
}

func TestBitgetExchangeInfo_GetAllSymbolInfoConvertsWithoutCache(t *testing.T) {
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
	storeBitgetRow(spot, BITGET_AC_SPOT, "ETHUSDT")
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

	all, err := info.GetAllSymbolInfo(BITGET_AC_SPOT)
	if err != nil {
		t.Fatalf("GetAllSymbolInfo failed: %v", err)
	}
	if len(all) != 1 || all[0].Symbol() != "ETHUSDT" {
		t.Fatalf("GetAllSymbolInfo=%s", formatSymbols(all))
	}
	if _, _, err := info.mapsForAccountType("BAD"); !errors.Is(err, ErrorAccountType) {
		t.Fatalf("mapsForAccountType error=%v", err)
	}
}

func TestOkxAndXcoin_GetSymbolInfoFromMapNil(t *testing.T) {
	okxInfo := &OkxExchangeInfo{}
	if _, ok := okxInfo.getSymbolInfoFromMap(nil, "BTC-USDT"); ok {
		t.Fatal("okx nil map should miss")
	}
	xcoinInfo := &XcoinExchangeInfo{}
	if _, ok := xcoinInfo.getSymbolInfoFromMap(nil, "BTC-USDT"); ok {
		t.Fatal("xcoin nil map should miss")
	}
}

func TestXcoinExchangeInfo_AccountTypesAndMissingSymbol(t *testing.T) {
	info := &XcoinExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *myxcoinapi.PublicRestPublicSymbolsResRow]())
	perp := GetPointer(NewMySyncMap[string, *myxcoinapi.PublicRestPublicSymbolsResRow]())
	futures := GetPointer(NewMySyncMap[string, *myxcoinapi.PublicRestPublicSymbolsResRow]())
	spot.Store("BTC-USDT", &myxcoinapi.PublicRestPublicSymbolsResRow{
		Symbol: "BTC-USDT", BaseCurrency: "BTC", QuoteCurrency: "USDT",
		BusinessType: XCOIN_ACCOUNT_TYPE_SPOT.String(), Status: "trading",
		TickSize: "0.01", QuantityPrecision: "4",
	})
	perp.Store("BTC-USDT-PERP", &myxcoinapi.PublicRestPublicSymbolsResRow{
		Symbol: "BTC-USDT-PERP", BaseCurrency: "BTC", QuoteCurrency: "USDT",
		BusinessType: XCOIN_ACCOUNT_TYPE_LINEAR_PERPETUAL.String(), Status: "trading",
		TickSize: "0.1", QuantityPrecision: "0", CtVal: "0.001", MaxLeverage: "50", ContractType: "perpetual",
	})
	futures.Store("BTC-USDT-250328", &myxcoinapi.PublicRestPublicSymbolsResRow{
		Symbol: "BTC-USDT-250328", BaseCurrency: "BTC", QuoteCurrency: "USDT",
		BusinessType: XCOIN_ACCOUNT_TYPE_LINEAR_FUTURES.String(), Status: "trading",
		PricePrecision: "2", QuantityPrecision: "0", CtVal: "0.001", MaxLeverage: "20", ContractType: "delivery",
	})
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.linearPerpetualSymbolMap = perp
		info.linearFuturesSymbolMap = futures
	})
	assertAccountReads(t, info, [][2]string{
		{XCOIN_ACCOUNT_TYPE_SPOT.String(), "BTC-USDT"},
		{XCOIN_ACCOUNT_TYPE_LINEAR_PERPETUAL.String(), "BTC-USDT-PERP"},
		{XCOIN_ACCOUNT_TYPE_LINEAR_FUTURES.String(), "BTC-USDT-250328"},
	})
}

func TestAsterExchangeInfo_AccountTypesAndMissingSymbol(t *testing.T) {
	info := &AsterExchangeInfo{}
	spot := GetPointer(NewMySyncMap[string, *myasterapi.SpotExchangeInfoResSymbol]())
	future := GetPointer(NewMySyncMap[string, *myasterapi.FutureExchangeInfoResSymbol]())
	spot.Store("BTCUSDT", &myasterapi.SpotExchangeInfoResSymbol{
		Symbol: "BTCUSDT", Status: "TRADING", BaseAsset: "BTC", QuoteAsset: "USDT", Filters: asterSpotFilters(),
	})
	future.Store("BTCUSDT", &myasterapi.FutureExchangeInfoResSymbol{
		Symbol: "BTCUSDT", Status: "TRADING", BaseAsset: "BTC", QuoteAsset: "USDT",
		ContractType: "PERPETUAL", Filters: binanceContractFilters(),
	})
	info.cache.publish(func() {
		info.spotSymbolMap = spot
		info.futureSymbolMap = future
	})
	assertAccountReads(t, info, [][2]string{
		{ASTER_AC_SPOT.String(), "BTCUSDT"},
		{ASTER_AC_FUTURE.String(), "BTCUSDT"},
	})
}

func TestSunxExchangeInfo_AccountTypesNilValueAndBadAccount(t *testing.T) {
	info := &SunxExchangeInfo{}
	swap := GetPointer(NewMySyncMap[string, *sunxContractInfo]())
	row := &sunxContractInfo{MinLeverage: "1", MaxLeverage: "50", MinVolume: "1", MaxVolume: "1000"}
	row.ContractCode = "BTC-USDT"
	row.ContractSize = 0.001
	row.PriceTick = 0.1
	row.ContractStatus = 1
	row.ContractType = "swap"
	swap.Store("BTC-USDT", row)
	swap.Store("NIL-USDT", nil)
	info.cache.publish(func() {
		info.swapSymbolMap = swap
	})

	got, err := info.GetSymbolInfo(SUNX_ACCOUNT_TYPE_SWAP.String(), "BTC-USDT")
	if err != nil {
		t.Fatalf("GetSymbolInfo failed: %v", err)
	}
	if got.BaseCoin() != "BTC" || got.QuoteCoin() != "USDT" {
		t.Fatalf("coins=%s/%s", got.BaseCoin(), got.QuoteCoin())
	}
	if _, err := info.GetSymbolInfo(SUNX_ACCOUNT_TYPE_SWAP.String(), "NIL-USDT"); !errors.Is(err, ErrorSymbolNotFound) {
		t.Fatalf("nil contract error=%v", err)
	}
	if _, err := info.GetAllSymbolInfo(SUNX_ACCOUNT_TYPE_SWAP.String()); !errors.Is(err, ErrorSymbolNotFound) {
		t.Fatalf("GetAllSymbolInfo nil contract error=%v", err)
	}
	if _, err := info.GetSymbolInfo("BAD", "BTC-USDT"); !errors.Is(err, ErrorAccountType) {
		t.Fatalf("bad account type error=%v", err)
	}
	if _, err := info.GetAllSymbolInfo("BAD"); !errors.Is(err, ErrorAccountType) {
		t.Fatalf("GetAllSymbolInfo bad account type error=%v", err)
	}
}

func TestOkxExchangeInfo_GetAllSymbolInfoDuringSnapshotSwitch(t *testing.T) {
	info := &OkxExchangeInfo{}
	publish := func(symbols ...string) {
		spot := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
		swap := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
		futures := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
		for _, symbol := range symbols {
			spot.Store(symbol, &myokxapi.PublicRestPublicInstrumentsResRow{
				InstId: symbol, InstType: "SPOT", BaseCcy: "BTC", QuoteCcy: "USDT",
				TickSz: "0.1", LotSz: "0.001", MinSz: "0.001", MaxLmtSz: "100", State: "live",
			})
		}
		info.cache.publish(func() {
			info.spotSymbolMap = spot
			info.swapSymbolMap = swap
			info.futuresSymbolMap = futures
		})
	}
	for i := 0; i < 40; i++ {
		publish("BTC-USDT", "ETH-USDT", "SOL-USDT")
		done := make(chan struct{})
		var all []TradeSymbolInfo
		var err error
		go func() {
			all, err = info.GetAllSymbolInfo(OKX_AC_SPOT.String())
			close(done)
		}()
		publish("BTC-USDT")
		<-done
		if err != nil {
			t.Fatalf("GetAllSymbolInfo failed: %v", err)
		}
		if len(all) != 1 && len(all) != 3 {
			t.Fatalf("GetAllSymbolInfo returned partial list len=%d", len(all))
		}
	}
}

func assertAccountReads(t *testing.T, info TradeExchangeInfo, cases [][2]string) {
	t.Helper()
	for _, tc := range cases {
		accountType, symbol := tc[0], tc[1]
		got, err := info.GetSymbolInfo(accountType, symbol)
		if err != nil {
			t.Fatalf("GetSymbolInfo(%s,%s) failed: %v", accountType, symbol, err)
		}
		if got.Symbol() != symbol {
			t.Fatalf("symbol=%s want %s", got.Symbol(), symbol)
		}
		all, err := info.GetAllSymbolInfo(accountType)
		if err != nil {
			t.Fatalf("GetAllSymbolInfo(%s) failed: %v", accountType, err)
		}
		if len(all) != 1 || all[0].Symbol() != symbol {
			t.Fatalf("GetAllSymbolInfo(%s)=%s", accountType, formatSymbols(all))
		}
		if _, err := info.GetSymbolInfo(accountType, "MISSING"); !errors.Is(err, ErrorSymbolNotFound) {
			t.Fatalf("missing %s/%s error=%v", accountType, symbol, err)
		}
	}
	if _, err := info.GetSymbolInfo("BAD", cases[0][1]); !errors.Is(err, ErrorAccountType) {
		t.Fatalf("bad account type error=%v", err)
	}
	if _, err := info.GetAllSymbolInfo("BAD"); !errors.Is(err, ErrorAccountType) {
		t.Fatalf("GetAllSymbolInfo bad account type error=%v", err)
	}
}

func formatSymbols(all []TradeSymbolInfo) string {
	out := make([]string, 0, len(all))
	for _, info := range all {
		out = append(out, info.Symbol())
	}
	return fmt.Sprintf("%v", out)
}
