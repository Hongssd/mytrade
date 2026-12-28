package mytrade

import (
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

func TestExchangeInfo_CurrentMapsReturnPublishedSnapshot(t *testing.T) {
	t.Parallel()

	t.Run("binance", func(t *testing.T) {
		info := &BinanceExchangeInfo{}
		spot := GetPointer(NewMySyncMap[string, *mybinanceapi.SpotExchangeInfoResSymbol]())
		future := GetPointer(NewMySyncMap[string, *mybinanceapi.FutureExchangeInfoResSymbol]())
		swap := GetPointer(NewMySyncMap[string, *mybinanceapi.SwapExchangeInfoResSymbol]())
		info.cache.publish(func() {
			info.spotSymbolMap = spot
			info.futureSymbolMap = future
			info.swapSymbolMap = swap
		})
		gotSpot, gotFuture, gotSwap := info.currentSymbolMaps()
		if gotSpot != spot || gotFuture != future || gotSwap != swap {
			t.Fatal("binance snapshot mismatch")
		}
	})

	t.Run("okx", func(t *testing.T) {
		info := &OkxExchangeInfo{}
		spot := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
		swap := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
		futures := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
		info.cache.publish(func() {
			info.spotSymbolMap = spot
			info.swapSymbolMap = swap
			info.futuresSymbolMap = futures
		})
		gotSpot, gotSwap, gotFutures := info.currentSymbolMaps()
		if gotSpot != spot || gotSwap != swap || gotFutures != futures {
			t.Fatal("okx snapshot mismatch")
		}
	})

	t.Run("bybit", func(t *testing.T) {
		info := &BybitExchangeInfo{}
		spot := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
		linear := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
		inverse := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
		info.cache.publish(func() {
			info.spotSymbolMap = spot
			info.linearSymbolMap = linear
			info.inverseSymbolMap = inverse
		})
		gotSpot, gotLinear, gotInverse := info.currentSymbolMaps()
		if gotSpot != spot || gotLinear != linear || gotInverse != inverse {
			t.Fatal("bybit snapshot mismatch")
		}
	})

	t.Run("gate", func(t *testing.T) {
		info := &GateExchangeInfo{}
		spot := GetPointer(NewMySyncMap[string, *mygateapi.PublicRestSpotCurrencyPairCommon]())
		futures := GetPointer(NewMySyncMap[string, *mygateapi.ContractCommon]())
		delivery := GetPointer(NewMySyncMap[string, *mygateapi.DeliveryContractCommon]())
		leverage := GetPointer(NewMySyncMap[string, decimal.Decimal]())
		info.cache.publish(func() {
			info.spotSymbolMap = spot
			info.futuresSymbolMap = futures
			info.deliverySymbolMap = delivery
			info.spotIsolatedMarginLeverage = leverage
		})
		gotSpot, gotFutures, gotDelivery, gotLeverage := info.currentSymbolMaps()
		if gotSpot != spot || gotFutures != futures || gotDelivery != delivery || gotLeverage != leverage {
			t.Fatal("gate snapshot mismatch")
		}
	})

	t.Run("bitget", func(t *testing.T) {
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
		gotSpot, gotMargin, gotUsdt, gotCoin, gotUsdc, gotSpotInfo, gotMarginInfo, gotUsdtInfo, gotCoinInfo, gotUsdcInfo := info.currentMaps()
		if gotSpot != spot || gotMargin != margin || gotUsdt != usdt || gotCoin != coin || gotUsdc != usdc {
			t.Fatal("bitget symbol snapshot mismatch")
		}
		if gotSpotInfo != spotInfo || gotMarginInfo != marginInfo || gotUsdtInfo != usdtInfo || gotCoinInfo != coinInfo || gotUsdcInfo != usdcInfo {
			t.Fatal("bitget info snapshot mismatch")
		}
	})

	t.Run("aster", func(t *testing.T) {
		info := &AsterExchangeInfo{}
		spot := GetPointer(NewMySyncMap[string, *myasterapi.SpotExchangeInfoResSymbol]())
		future := GetPointer(NewMySyncMap[string, *myasterapi.FutureExchangeInfoResSymbol]())
		info.cache.publish(func() {
			info.spotSymbolMap = spot
			info.futureSymbolMap = future
		})
		gotSpot, gotFuture := info.currentSymbolMaps()
		if gotSpot != spot || gotFuture != future {
			t.Fatal("aster snapshot mismatch")
		}
	})

	t.Run("sunx", func(t *testing.T) {
		info := &SunxExchangeInfo{}
		swap := GetPointer(NewMySyncMap[string, *sunxContractInfo]())
		info.cache.publish(func() {
			info.swapSymbolMap = swap
		})
		if info.currentSwapSymbolMap() != swap {
			t.Fatal("sunx snapshot mismatch")
		}
	})

	t.Run("xcoin", func(t *testing.T) {
		info := &XcoinExchangeInfo{}
		spot := GetPointer(NewMySyncMap[string, *myxcoinapi.PublicRestPublicSymbolsResRow]())
		perp := GetPointer(NewMySyncMap[string, *myxcoinapi.PublicRestPublicSymbolsResRow]())
		futures := GetPointer(NewMySyncMap[string, *myxcoinapi.PublicRestPublicSymbolsResRow]())
		info.cache.publish(func() {
			info.spotSymbolMap = spot
			info.linearPerpetualSymbolMap = perp
			info.linearFuturesSymbolMap = futures
		})
		gotSpot, gotPerp, gotFutures := info.currentSymbolMaps()
		if gotSpot != spot || gotPerp != perp || gotFutures != futures {
			t.Fatal("xcoin snapshot mismatch")
		}
	})
}

func TestGetTradeExchangeInfo_UnsupportedExchange(t *testing.T) {
	m := NewExchangeManager()
	if _, err := m.getTradeExchangeInfo("NOT_EXISTS"); err == nil {
		t.Fatal("unsupported exchange should fail")
	}
}

func TestRefreshExchangeInfo_UnsupportedExchange(t *testing.T) {
	m := NewExchangeManager()
	if err := m.RefreshExchangeInfo("NOT_EXISTS"); err == nil {
		t.Fatal("unsupported exchange refresh should fail")
	}
}
