package mytrade

import (
	"github.com/Hongssd/mybybitapi"
)

type BybitExchangeInfo struct {
	ExchangeBase
	cache                  exchangeInfoCache
	spotSymbolMap          *MySyncMap[string, *mybybitapi.InstrumentsInfoResRow]
	linearSymbolMap        *MySyncMap[string, *mybybitapi.InstrumentsInfoResRow]
	inverseSymbolMap       *MySyncMap[string, *mybybitapi.InstrumentsInfoResRow]
	spotExchangeInfoMap    *MySyncMap[string, TradeSymbolInfo]
	linearExchangeInfoMap  *MySyncMap[string, TradeSymbolInfo]
	inverseExchangeInfoMap *MySyncMap[string, TradeSymbolInfo]
}

type bybitSymbolInfo struct {
	symbolInfo
}

func (b *BybitExchangeInfo) loadExchangeInfo() error {
	spotSymbolMap := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
	linearSymbolMap := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
	inverseSymbolMap := GetPointer(NewMySyncMap[string, *mybybitapi.InstrumentsInfoResRow]())
	var err error
	spotRes, err := requireExchangeInfoResult(mybybitapi.NewRestClient("", "").PublicRestClient().
		NewMarketInstrumentsInfo().Category(BYBIT_AC_SPOT.String()).Limit(1000).Do())
	if err != nil {
		return err
	}
	for _, v := range spotRes.Result.List {
		newSymbol := v
		spotSymbolMap.Store(v.Symbol, &newSymbol)
	}
	//bybit独有检测翻页
	for spotRes.Result.NextPageCursor != "" {
		spotRes, err = requireExchangeInfoResult(mybybitapi.NewRestClient("", "").PublicRestClient().
			NewMarketInstrumentsInfo().Category(BYBIT_AC_SPOT.String()).Limit(1000).Cursor(spotRes.Result.NextPageCursor).Do())
		if err != nil {
			return err
		}
		for _, v := range spotRes.Result.List {
			newSymbol := v
			spotSymbolMap.Store(v.Symbol, &newSymbol)
		}
	}

	linearRes, err := requireExchangeInfoResult(mybybitapi.NewRestClient("", "").PublicRestClient().
		NewMarketInstrumentsInfo().Category(BYBIT_AC_LINEAR.String()).Limit(1000).Do())
	if err != nil {
		return err
	}
	for _, v := range linearRes.Result.List {
		newSymbol := v
		linearSymbolMap.Store(v.Symbol, &newSymbol)
	}

	//bybit独有检测翻页
	for linearRes.Result.NextPageCursor != "" {
		linearRes, err = requireExchangeInfoResult(mybybitapi.NewRestClient("", "").PublicRestClient().
			NewMarketInstrumentsInfo().Category(BYBIT_AC_LINEAR.String()).Limit(1000).Cursor(linearRes.Result.NextPageCursor).Do())
		if err != nil {
			return err
		}
		for _, v := range linearRes.Result.List {
			newSymbol := v
			linearSymbolMap.Store(v.Symbol, &newSymbol)
		}
	}

	inverseRes, err := requireExchangeInfoResult(mybybitapi.NewRestClient("", "").PublicRestClient().
		NewMarketInstrumentsInfo().Category(BYBIT_AC_INVERSE.String()).Limit(1000).Do())
	if err != nil {
		return err
	}
	for _, v := range inverseRes.Result.List {
		newSymbol := v
		inverseSymbolMap.Store(v.Symbol, &newSymbol)
	}

	//bybit独有检测翻页
	for inverseRes.Result.NextPageCursor != "" {
		inverseRes, err = requireExchangeInfoResult(mybybitapi.NewRestClient("", "").PublicRestClient().
			NewMarketInstrumentsInfo().Category(BYBIT_AC_INVERSE.String()).Limit(1000).Cursor(inverseRes.Result.NextPageCursor).Do())
		if err != nil {
			return err
		}
		for _, v := range inverseRes.Result.List {
			newSymbol := v
			inverseSymbolMap.Store(v.Symbol, &newSymbol)
		}
	}
	b.cache.publish(func() {
		b.spotSymbolMap = spotSymbolMap
		b.linearSymbolMap = linearSymbolMap
		b.inverseSymbolMap = inverseSymbolMap
		b.spotExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		b.linearExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		b.inverseExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	})

	return nil
}

func (b *BybitExchangeInfo) Refresh() error {
	return b.cache.refresh(b.loadExchangeInfo)
}

func (b *BybitExchangeInfo) currentSymbolMaps() (
	*MySyncMap[string, *mybybitapi.InstrumentsInfoResRow],
	*MySyncMap[string, *mybybitapi.InstrumentsInfoResRow],
	*MySyncMap[string, *mybybitapi.InstrumentsInfoResRow],
) {
	var spotSymbolMap *MySyncMap[string, *mybybitapi.InstrumentsInfoResRow]
	var linearSymbolMap *MySyncMap[string, *mybybitapi.InstrumentsInfoResRow]
	var inverseSymbolMap *MySyncMap[string, *mybybitapi.InstrumentsInfoResRow]
	b.cache.snapshot(func() {
		spotSymbolMap = b.spotSymbolMap
		linearSymbolMap = b.linearSymbolMap
		inverseSymbolMap = b.inverseSymbolMap
	})
	return spotSymbolMap, linearSymbolMap, inverseSymbolMap
}

func (b *BybitExchangeInfo) GetSymbolInfo(accountType string, symbol string) (TradeSymbolInfo, error) {
	if err := b.cache.ensureLoaded(b.loadExchangeInfo); err != nil {
		return nil, err
	}
	spotSymbolMap, linearSymbolMap, inverseSymbolMap := b.currentSymbolMaps()
	if spotSymbolMap == nil || linearSymbolMap == nil || inverseSymbolMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	return b.lookupSymbolInfo(accountType, symbol, spotSymbolMap, linearSymbolMap, inverseSymbolMap)
}

func (b *BybitExchangeInfo) lookupSymbolInfo(
	accountType string,
	symbol string,
	spotSymbolMap *MySyncMap[string, *mybybitapi.InstrumentsInfoResRow],
	linearSymbolMap *MySyncMap[string, *mybybitapi.InstrumentsInfoResRow],
	inverseSymbolMap *MySyncMap[string, *mybybitapi.InstrumentsInfoResRow],
) (TradeSymbolInfo, error) {
	var pricePrecision, amtPrecision, maxOrderNum int
	var tickSize, minPrice, maxPrice = "0", "0", "0"
	var lotSize, minAmt, maxLmtAmt, maxMktAmt = "0", "0", "0", "0"
	var minNotional = "0"
	var baseCoin, quoteCoin string
	var isTrading, isContract, isContractAmt bool
	var contractSize, contractCoin, contractType = "0", "", ""
	var minLeverage, maxLeverage, stepLeverage = "0", "0", "0"
	switch BybitAccountType(accountType) {
	case BYBIT_AC_SPOT:
		v, ok := spotSymbolMap.Load(symbol)
		if !ok || v == nil {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = v.BaseCoin, v.QuoteCoin
		isTrading, isContract, isContractAmt = v.Status == "Trading", false, false
		tickSize = v.PriceFilter.TickSize
		pricePrecision = countDecimalPlaces(tickSize)
		if v.PriceFilter.MinPrice != "" {
			minPrice = v.PriceFilter.MinPrice
		}
		if v.PriceFilter.MaxPrice != "" {
			maxPrice = v.PriceFilter.MaxPrice
		}
		lotSize = v.LotSizeFilter.BasePrecision
		amtPrecision = countDecimalPlaces(lotSize)
		minAmt = v.LotSizeFilter.MinOrderQty
		maxLmtAmt = v.LotSizeFilter.MaxOrderQty
		if v.LotSizeFilter.MaxMktOrderQty != "" {
			maxMktAmt = v.LotSizeFilter.MaxMktOrderQty
		}
		if v.LotSizeFilter.MinNotionalValue != "" {
			minNotional = v.LotSizeFilter.MinNotionalValue
		}
	case BYBIT_AC_LINEAR:
		v, ok := linearSymbolMap.Load(symbol)
		if !ok || v == nil {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = v.BaseCoin, v.QuoteCoin
		isTrading, isContract, isContractAmt = v.Status == "Trading", true, false
		tickSize = v.PriceFilter.TickSize
		pricePrecision = countDecimalPlaces(tickSize)
		if v.PriceFilter.MinPrice != "" {
			minPrice = v.PriceFilter.MinPrice
		}
		if v.PriceFilter.MaxPrice != "" {
			maxPrice = v.PriceFilter.MaxPrice
		}
		lotSize = v.LotSizeFilter.QtyStep
		amtPrecision = countDecimalPlaces(lotSize)
		minAmt = v.LotSizeFilter.MinOrderQty
		maxLmtAmt = v.LotSizeFilter.MaxOrderQty
		if v.LotSizeFilter.MaxMktOrderQty != "" {
			maxMktAmt = v.LotSizeFilter.MaxMktOrderQty
		}
		if v.LotSizeFilter.MinNotionalValue != "" {
			minNotional = v.LotSizeFilter.MinNotionalValue
		}
		maxLeverage = v.LinearDetails.LeverageFilter.MaxLeverage
		minLeverage = v.LinearDetails.LeverageFilter.MinLeverage
		stepLeverage = v.LinearDetails.LeverageFilter.LeverageStep
		contractType = v.ContractType
	case BYBIT_AC_INVERSE:
		v, ok := inverseSymbolMap.Load(symbol)
		if !ok || v == nil {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = v.QuoteCoin, v.BaseCoin
		isTrading, isContract, isContractAmt = v.Status == "Trading", true, true
		contractSize, contractCoin = "1", v.QuoteCoin
		tickSize = v.PriceFilter.TickSize
		pricePrecision = countDecimalPlaces(tickSize)
		if v.PriceFilter.MinPrice != "" {
			minPrice = v.PriceFilter.MinPrice
		}
		if v.PriceFilter.MaxPrice != "" {
			maxPrice = v.PriceFilter.MaxPrice
		}
		lotSize = v.LotSizeFilter.QtyStep
		amtPrecision = countDecimalPlaces(lotSize)
		minAmt = v.LotSizeFilter.MinOrderQty
		maxLmtAmt = v.LotSizeFilter.MaxOrderQty
		if v.LotSizeFilter.MaxMktOrderQty != "" {
			maxMktAmt = v.LotSizeFilter.MaxMktOrderQty
		}
		if v.LotSizeFilter.MinNotionalValue != "" {
			minNotional = v.LotSizeFilter.MinNotionalValue
		}
		maxLeverage = v.LinearDetails.LeverageFilter.MaxLeverage
		minLeverage = v.LinearDetails.LeverageFilter.MinLeverage
		stepLeverage = v.LinearDetails.LeverageFilter.LeverageStep
		contractType = v.ContractType
	default:
		return nil, ErrorAccountType
	}
	return &bybitSymbolInfo{symbolInfo: symbolInfo{
		symbolInfoStruct: symbolInfoStruct{
			Exchange:      BYBIT_NAME.String(),
			AccountType:   accountType,
			Symbol:        symbol,
			BaseCoin:      baseCoin,
			QuoteCoin:     quoteCoin,
			IsTrading:     isTrading,
			IsContract:    isContract,
			IsContractAmt: isContractAmt,
			ContractSize:  contractSize,
			ContractCoin:  contractCoin,
			ContractType:  contractType,

			PricePrecision: pricePrecision,
			AmtPrecision:   amtPrecision,

			TickSize: tickSize,
			MinPrice: minPrice,
			MaxPrice: maxPrice,

			LotSize:   lotSize,
			MinAmt:    minAmt,
			MaxLmtAmt: maxLmtAmt,
			MaxMktAmt: maxMktAmt,

			MaxLeverage:  maxLeverage,
			MinLeverage:  minLeverage,
			StepLeverage: stepLeverage,
			MaxOrderNum:  maxOrderNum,
			MinNotional:  minNotional,
		},
	}}, nil
}

func (b *BybitExchangeInfo) GetAllSymbolInfo(accountType string) ([]TradeSymbolInfo, error) {
	if err := b.cache.ensureLoaded(b.loadExchangeInfo); err != nil {
		return nil, err
	}
	spotSymbolMap, linearSymbolMap, inverseSymbolMap := b.currentSymbolMaps()
	if spotSymbolMap == nil || linearSymbolMap == nil || inverseSymbolMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	switch BybitAccountType(accountType) {
	case BYBIT_AC_SPOT:
		return collectSymbolInfos(spotSymbolMap, func(symbol string, _ *mybybitapi.InstrumentsInfoResRow) (TradeSymbolInfo, error) {
			return b.lookupSymbolInfo(accountType, symbol, spotSymbolMap, linearSymbolMap, inverseSymbolMap)
		})
	case BYBIT_AC_LINEAR:
		return collectSymbolInfos(linearSymbolMap, func(symbol string, _ *mybybitapi.InstrumentsInfoResRow) (TradeSymbolInfo, error) {
			return b.lookupSymbolInfo(accountType, symbol, spotSymbolMap, linearSymbolMap, inverseSymbolMap)
		})
	case BYBIT_AC_INVERSE:
		return collectSymbolInfos(inverseSymbolMap, func(symbol string, _ *mybybitapi.InstrumentsInfoResRow) (TradeSymbolInfo, error) {
			return b.lookupSymbolInfo(accountType, symbol, spotSymbolMap, linearSymbolMap, inverseSymbolMap)
		})
	default:
		return nil, ErrorAccountType
	}
}
