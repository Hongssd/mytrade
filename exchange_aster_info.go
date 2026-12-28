package mytrade

import (
	"github.com/Hongssd/myasterapi"
)

type AsterExchangeInfo struct {
	ExchangeBase
	cache                 exchangeInfoCache
	spotSymbolMap         *MySyncMap[string, *myasterapi.SpotExchangeInfoResSymbol]
	futureSymbolMap       *MySyncMap[string, *myasterapi.FutureExchangeInfoResSymbol]
	spotExchangeInfoMap   *MySyncMap[string, TradeSymbolInfo]
	futureExchangeInfoMap *MySyncMap[string, TradeSymbolInfo]
}

type asterSymbolInfo struct {
	symbolInfo
}

func (b *AsterExchangeInfo) loadExchangeInfo() error {
	spotSymbolMap := GetPointer(NewMySyncMap[string, *myasterapi.SpotExchangeInfoResSymbol]())
	futureSymbolMap := GetPointer(NewMySyncMap[string, *myasterapi.FutureExchangeInfoResSymbol]())

	var err error
	spotRes, err := requireExchangeInfoResult(aster.NewSpotRestClient("", "").NewExchangeInfo().Do())
	if err != nil {
		return err
	}
	futureRes, err := requireExchangeInfoResult(aster.NewFutureRestClient("", "").NewExchangeInfo().Do())
	if err != nil {
		return err
	}

	for _, v := range spotRes.Symbols {
		newSymbol := v
		spotSymbolMap.Store(v.Symbol, &newSymbol)
	}
	for _, v := range futureRes.Symbols {
		newSymbol := v
		futureSymbolMap.Store(v.Symbol, &newSymbol)
	}

	b.cache.publish(func() {
		b.spotSymbolMap = spotSymbolMap
		b.futureSymbolMap = futureSymbolMap
		b.spotExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		b.futureExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	})

	return nil
}

func (b *AsterExchangeInfo) Refresh() error {
	return b.cache.refresh(b.loadExchangeInfo)
}

func (b *AsterExchangeInfo) currentSymbolMaps() (
	*MySyncMap[string, *myasterapi.SpotExchangeInfoResSymbol],
	*MySyncMap[string, *myasterapi.FutureExchangeInfoResSymbol],
) {
	var spotSymbolMap *MySyncMap[string, *myasterapi.SpotExchangeInfoResSymbol]
	var futureSymbolMap *MySyncMap[string, *myasterapi.FutureExchangeInfoResSymbol]
	b.cache.snapshot(func() {
		spotSymbolMap = b.spotSymbolMap
		futureSymbolMap = b.futureSymbolMap
	})
	return spotSymbolMap, futureSymbolMap
}

func (b *AsterExchangeInfo) GetSymbolInfo(accountType string, symbol string) (TradeSymbolInfo, error) {
	if err := b.cache.ensureLoaded(b.loadExchangeInfo); err != nil {
		return nil, err
	}
	spotSymbolMap, futureSymbolMap := b.currentSymbolMaps()
	if spotSymbolMap == nil || futureSymbolMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	return b.lookupSymbolInfo(accountType, symbol, spotSymbolMap, futureSymbolMap)
}

func (b *AsterExchangeInfo) lookupSymbolInfo(
	accountType string,
	symbol string,
	spotSymbolMap *MySyncMap[string, *myasterapi.SpotExchangeInfoResSymbol],
	futureSymbolMap *MySyncMap[string, *myasterapi.FutureExchangeInfoResSymbol],
) (TradeSymbolInfo, error) {
	var pricePrecision, amtPrecision, maxOrderNum int
	var tickSize, minPrice, maxPrice = "0", "0", "0"
	var lotSize, minAmt, maxLmtAmt, maxMktAmt = "0", "0", "0", "0"
	var minNotional = "0"
	var baseCoin, quoteCoin string
	var isTrading, isContract, isContractAmt bool
	var contractSize, contractCoin, contractType = "0", "", ""
	var minLeverage, maxLeverage, stepLeverage = "0", "0", "0"
	switch AsterAccountType(accountType) {
	case ASTER_AC_SPOT:
		v, ok := spotSymbolMap.Load(symbol)
		if !ok || v == nil {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = v.BaseAsset, v.QuoteAsset
		isTrading, isContract, isContractAmt = v.Status == "TRADING", false, false
		for _, m := range v.Filters {
			switch m["filterType"].(string) {
			case "PRICE_FILTER":
				pricePrecision = countDecimalPlaces(m["tickSize"].(string))
				tickSize = m["tickSize"].(string)
				minPrice = m["minPrice"].(string)
				maxPrice = m["maxPrice"].(string)
			case "LOT_SIZE":
				amtPrecision = countDecimalPlaces(m["stepSize"].(string))
				lotSize = m["stepSize"].(string)
				minAmt = m["minQty"].(string)
				maxLmtAmt = m["maxQty"].(string)
			case "MARKET_LOT_SIZE":
				maxMktAmt = m["maxQty"].(string)
			case "MAX_NUM_ORDERS":
				maxOrderNum = int(m["limit"].(float64))
			case "NOTIONAL":
				minNotional = m["minNotional"].(string)
			default:
				continue
			}
		}
	case ASTER_AC_FUTURE:
		v, ok := futureSymbolMap.Load(symbol)
		if !ok || v == nil {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = v.BaseAsset, v.QuoteAsset
		isTrading, isContract, isContractAmt = v.Status == "TRADING", true, false
		contractType = v.ContractType
		for _, m := range v.Filters {
			switch m["filterType"].(string) {
			case "PRICE_FILTER":
				pricePrecision = countDecimalPlaces(m["tickSize"].(string))
				tickSize = m["tickSize"].(string)
				minPrice = m["minPrice"].(string)
				maxPrice = m["maxPrice"].(string)
			case "LOT_SIZE":
				amtPrecision = countDecimalPlaces(m["stepSize"].(string))
				lotSize = m["stepSize"].(string)
				minAmt = m["minQty"].(string)
				maxLmtAmt = m["maxQty"].(string)
			case "MARKET_LOT_SIZE":
				maxMktAmt = m["maxQty"].(string)
			case "MAX_NUM_ORDERS":
				maxOrderNum = int(m["limit"].(float64))
			case "MIN_NOTIONAL":
				minNotional = m["notional"].(string)
			default:
				continue
			}
		}

	default:
		return nil, ErrorAccountType
	}
	return &asterSymbolInfo{symbolInfo: symbolInfo{
		symbolInfoStruct: symbolInfoStruct{
			Exchange:      ASTER_NAME.String(),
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

func (b *AsterExchangeInfo) GetAllSymbolInfo(accountType string) ([]TradeSymbolInfo, error) {
	if err := b.cache.ensureLoaded(b.loadExchangeInfo); err != nil {
		return nil, err
	}
	spotSymbolMap, futureSymbolMap := b.currentSymbolMaps()
	if spotSymbolMap == nil || futureSymbolMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}

	switch AsterAccountType(accountType) {
	case ASTER_AC_SPOT:
		return collectSymbolInfos(spotSymbolMap, func(symbol string, _ *myasterapi.SpotExchangeInfoResSymbol) (TradeSymbolInfo, error) {
			return b.lookupSymbolInfo(accountType, symbol, spotSymbolMap, futureSymbolMap)
		})
	case ASTER_AC_FUTURE:
		return collectSymbolInfos(futureSymbolMap, func(symbol string, _ *myasterapi.FutureExchangeInfoResSymbol) (TradeSymbolInfo, error) {
			return b.lookupSymbolInfo(accountType, symbol, spotSymbolMap, futureSymbolMap)
		})
	default:
		return nil, ErrorAccountType
	}
}
