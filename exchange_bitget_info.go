package mytrade

import (
	"strconv"
	"strings"

	mybitgetapi "github.com/Hongssd/mybitgetapi"
	"github.com/shopspring/decimal"
)

type BitgetExchangeInfo struct {
	ExchangeBase
	cache exchangeInfoCache

	spotSymbolMap        *MySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]
	marginSymbolMap      *MySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]
	usdtFuturesSymbolMap *MySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]
	coinFuturesSymbolMap *MySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]
	usdcFuturesSymbolMap *MySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]

	spotExchangeInfoMap        *MySyncMap[string, TradeSymbolInfo]
	marginExchangeInfoMap      *MySyncMap[string, TradeSymbolInfo]
	usdtFuturesExchangeInfoMap *MySyncMap[string, TradeSymbolInfo]
	coinFuturesExchangeInfoMap *MySyncMap[string, TradeSymbolInfo]
	usdcFuturesExchangeInfoMap *MySyncMap[string, TradeSymbolInfo]
}

type bitgetSymbolInfo struct {
	symbolInfo
}

func (e *BitgetExchangeInfo) preCheckAccountType(accountType string) bool {
	switch accountType {
	case BITGET_AC_SPOT, BITGET_AC_MARGIN, BITGET_AC_USDT_FUTURES, BITGET_AC_COIN_FUTURES, BITGET_AC_USDC_FUTURES:
		return true
	default:
		return false
	}
}

func (e *BitgetExchangeInfo) loadExchangeInfo() error {
	pub := mybitgetapi.NewRestClient("", "", "").PublicRestClient()
	spotSymbolMap := GetPointer(NewMySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]())
	marginSymbolMap := GetPointer(NewMySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]())
	usdtFuturesSymbolMap := GetPointer(NewMySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]())
	coinFuturesSymbolMap := GetPointer(NewMySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]())
	usdcFuturesSymbolMap := GetPointer(NewMySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]())

	loadByCategory := func(category string, target *MySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow]) error {
		res, err := requireExchangeInfoResult(pub.NewPublicRestUtaMarketInstruments().Category(category).Do())
		if err != nil {
			return err
		}
		for _, row := range res.Data {
			r := row
			target.Store(row.Symbol, &r)
		}
		return nil
	}
	if err := loadByCategory(BITGET_AC_SPOT, spotSymbolMap); err != nil {
		return err
	}
	if err := loadByCategory(BITGET_AC_MARGIN, marginSymbolMap); err != nil {
		return err
	}
	if err := loadByCategory(BITGET_AC_USDT_FUTURES, usdtFuturesSymbolMap); err != nil {
		return err
	}
	if err := loadByCategory(BITGET_AC_COIN_FUTURES, coinFuturesSymbolMap); err != nil {
		return err
	}
	if err := loadByCategory(BITGET_AC_USDC_FUTURES, usdcFuturesSymbolMap); err != nil {
		return err
	}

	e.cache.publish(func() {
		e.spotSymbolMap = spotSymbolMap
		e.marginSymbolMap = marginSymbolMap
		e.usdtFuturesSymbolMap = usdtFuturesSymbolMap
		e.coinFuturesSymbolMap = coinFuturesSymbolMap
		e.usdcFuturesSymbolMap = usdcFuturesSymbolMap
		e.spotExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		e.marginExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		e.usdtFuturesExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		e.coinFuturesExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		e.usdcFuturesExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	})
	return nil
}

func (e *BitgetExchangeInfo) Refresh() error {
	return e.cache.refresh(e.loadExchangeInfo)
}

func (e *BitgetExchangeInfo) currentMaps() (
	spotSymbolMap, marginSymbolMap, usdtFuturesSymbolMap, coinFuturesSymbolMap, usdcFuturesSymbolMap *MySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow],
	spotExchangeInfoMap, marginExchangeInfoMap, usdtFuturesExchangeInfoMap, coinFuturesExchangeInfoMap, usdcFuturesExchangeInfoMap *MySyncMap[string, TradeSymbolInfo],
) {
	e.cache.snapshot(func() {
		spotSymbolMap = e.spotSymbolMap
		marginSymbolMap = e.marginSymbolMap
		usdtFuturesSymbolMap = e.usdtFuturesSymbolMap
		coinFuturesSymbolMap = e.coinFuturesSymbolMap
		usdcFuturesSymbolMap = e.usdcFuturesSymbolMap
		spotExchangeInfoMap = e.spotExchangeInfoMap
		marginExchangeInfoMap = e.marginExchangeInfoMap
		usdtFuturesExchangeInfoMap = e.usdtFuturesExchangeInfoMap
		coinFuturesExchangeInfoMap = e.coinFuturesExchangeInfoMap
		usdcFuturesExchangeInfoMap = e.usdcFuturesExchangeInfoMap
	})
	return
}

func (e *BitgetExchangeInfo) mapsForAccountType(accountType string) (
	*MySyncMap[string, *mybitgetapi.PublicRestUtaMarketInstrumentsResRow],
	*MySyncMap[string, TradeSymbolInfo],
	error,
) {
	spotSymbolMap, marginSymbolMap, usdtFuturesSymbolMap, coinFuturesSymbolMap, usdcFuturesSymbolMap,
		spotExchangeInfoMap, marginExchangeInfoMap, usdtFuturesExchangeInfoMap, coinFuturesExchangeInfoMap, usdcFuturesExchangeInfoMap := e.currentMaps()
	switch accountType {
	case BITGET_AC_SPOT:
		return spotSymbolMap, spotExchangeInfoMap, nil
	case BITGET_AC_MARGIN:
		return marginSymbolMap, marginExchangeInfoMap, nil
	case BITGET_AC_USDT_FUTURES:
		return usdtFuturesSymbolMap, usdtFuturesExchangeInfoMap, nil
	case BITGET_AC_COIN_FUTURES:
		return coinFuturesSymbolMap, coinFuturesExchangeInfoMap, nil
	case BITGET_AC_USDC_FUTURES:
		return usdcFuturesSymbolMap, usdcFuturesExchangeInfoMap, nil
	default:
		return nil, nil, ErrorAccountType
	}
}

func (e *BitgetExchangeInfo) GetSymbolInfo(accountType, symbol string) (TradeSymbolInfo, error) {
	if err := e.cache.ensureLoaded(e.loadExchangeInfo); err != nil {
		return nil, err
	}

	if !e.preCheckAccountType(accountType) {
		return nil, ErrorAccountType
	}
	symbolMap, infoMap, err := e.mapsForAccountType(accountType)
	if err != nil {
		return nil, err
	}
	if symbolMap == nil || infoMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	if v, ok := infoMap.Load(symbol); ok {
		if v == nil {
			return nil, ErrorSymbolNotFound
		}
		return v, nil
	}

	row, ok := symbolMap.Load(symbol)
	if !ok || row == nil {
		return nil, ErrorSymbolNotFound
	}
	info, convErr := bitgetRowToSymbolInfo(row, accountType)
	if convErr != nil {
		return nil, convErr
	}
	infoMap.Store(symbol, info)
	return info, nil
}

func (e *BitgetExchangeInfo) GetAllSymbolInfo(accountType string) ([]TradeSymbolInfo, error) {
	if err := e.cache.ensureLoaded(e.loadExchangeInfo); err != nil {
		return nil, err
	}

	if !e.preCheckAccountType(accountType) {
		return nil, ErrorAccountType
	}
	symbolMap, infoMap, err := e.mapsForAccountType(accountType)
	if err != nil {
		return nil, err
	}
	if symbolMap == nil || infoMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	return collectSymbolInfos(symbolMap, func(symbol string, row *mybitgetapi.PublicRestUtaMarketInstrumentsResRow) (TradeSymbolInfo, error) {
		if v, ok := infoMap.Load(symbol); ok {
			if v == nil {
				return nil, ErrorSymbolNotFound
			}
			return v, nil
		}
		if row == nil {
			return nil, ErrorSymbolNotFound
		}
		info, convErr := bitgetRowToSymbolInfo(row, accountType)
		if convErr != nil {
			return nil, convErr
		}
		infoMap.Store(symbol, info)
		return info, nil
	})
}

func bitgetDecimalStepFromPrecision(precStr string) string {
	n, err := strconv.Atoi(strings.TrimSpace(precStr))
	if err != nil || n <= 0 {
		return "1"
	}
	if n == 1 {
		return "0.1"
	}
	return "0." + strings.Repeat("0", n-1) + "1"
}

func parseBitgetLeverage(raw string) (decimal.Decimal, error) {
	return decimal.NewFromString(strings.TrimSpace(raw))
}

func bitgetMarginLeverage(crossedRaw, isolatedRaw string) (string, string, error) {
	crossedLeverage, err := parseBitgetLeverage(crossedRaw)
	if err != nil {
		return "", "", err
	}
	isolatedLeverage, err := parseBitgetLeverage(isolatedRaw)
	if err != nil {
		return "", "", err
	}
	if crossedLeverage.GreaterThan(isolatedLeverage) {
		return isolatedLeverage.String(), "0", nil
	}
	return crossedLeverage.String(), "0", nil
}

func bitgetRowToSymbolInfo(row *mybitgetapi.PublicRestUtaMarketInstrumentsResRow, requestedAccountType string) (*bitgetSymbolInfo, error) {
	pricePrec, _ := strconv.Atoi(strings.TrimSpace(row.PricePrecision))
	qtyPrec, _ := strconv.Atoi(strings.TrimSpace(row.QuantityPrecision))
	tickSize := strings.TrimSpace(row.PriceMultiplier)
	if tickSize == "" {
		tickSize = bitgetDecimalStepFromPrecision(row.PricePrecision)
	}
	lotSize := strings.TrimSpace(row.QuantityMultiplier)
	if lotSize == "" {
		lotSize = bitgetDecimalStepFromPrecision(row.QuantityPrecision)
	}

	isContract := strings.Contains(row.Category, "FUTURES")
	isTrading := row.Status == "online"

	minAmt := row.MinOrderQty
	minNotional := row.MinOrderAmount
	if minAmt == "" {
		minAmt = "0"
	}
	if minNotional == "" {
		minNotional = "0"
	}

	maxLmt := row.MaxOrderQty
	maxMkt := row.MaxMarketOrderQty
	if maxLmt == "" {
		maxLmt = "0"
	}
	if maxMkt == "" {
		maxMkt = "0"
	}

	maxOrderNum, _ := strconv.Atoi(strings.TrimSpace(row.MaxSymbolOrderNum))

	contractSize := "1"
	contractCoin := row.BaseCoin
	if !isContract {
		contractSize = "0"
		contractCoin = ""
	}

	var maxLeverage, minLeverage string
	if row.Category == BITGET_AC_MARGIN {
		var leverageErr error
		maxLeverage, minLeverage, leverageErr = bitgetMarginLeverage(row.MaxCrossedLeverage, row.MaxIsolatedLeverage)
		if leverageErr != nil {
			return nil, leverageErr
		}
	} else {
		maxLeverage = row.MaxLeverage
		minLeverage = row.MinLeverage
	}

	return &bitgetSymbolInfo{symbolInfo: symbolInfo{symbolInfoStruct: symbolInfoStruct{
		Exchange:       BITGET_NAME.String(),
		AccountType:    requestedAccountType,
		Symbol:         row.Symbol,
		BaseCoin:       row.BaseCoin,
		QuoteCoin:      row.QuoteCoin,
		IsTrading:      isTrading,
		IsContract:     isContract,
		IsContractAmt:  false,
		ContractSize:   contractSize,
		ContractCoin:   contractCoin,
		ContractType:   row.Type,
		PricePrecision: pricePrec,
		AmtPrecision:   qtyPrec,
		TickSize:       tickSize,
		MinPrice:       "0",
		MaxPrice:       "0",
		LotSize:        lotSize,
		MinAmt:         minAmt,
		MaxLmtAmt:      maxLmt,
		MaxMktAmt:      maxMkt,
		MaxLeverage:    maxLeverage,
		MinLeverage:    minLeverage,
		StepLeverage:   "1",
		MaxOrderNum:    maxOrderNum,
		MinNotional:    minNotional,
	}}}, nil
}
