package mytrade

import (
	"strconv"

	"github.com/Hongssd/mybinanceapi"
)

type BinanceExchangeInfo struct {
	ExchangeBase
	cache                 exchangeInfoCache
	spotSymbolMap         *MySyncMap[string, *mybinanceapi.SpotExchangeInfoResSymbol]
	futureSymbolMap       *MySyncMap[string, *mybinanceapi.FutureExchangeInfoResSymbol]
	swapSymbolMap         *MySyncMap[string, *mybinanceapi.SwapExchangeInfoResSymbol]
	spotExchangeInfoMap   *MySyncMap[string, TradeSymbolInfo]
	futureExchangeInfoMap *MySyncMap[string, TradeSymbolInfo]
	swapExchangeInfoMap   *MySyncMap[string, TradeSymbolInfo]
}

type binanceSymbolInfo struct {
	symbolInfo
}

func (b *BinanceExchangeInfo) loadExchangeInfo() error {
	spotSymbolMap := GetPointer(NewMySyncMap[string, *mybinanceapi.SpotExchangeInfoResSymbol]())
	futureSymbolMap := GetPointer(NewMySyncMap[string, *mybinanceapi.FutureExchangeInfoResSymbol]())
	swapSymbolMap := GetPointer(NewMySyncMap[string, *mybinanceapi.SwapExchangeInfoResSymbol]())
	var err error
	spotRes, err := requireExchangeInfoResult(binance.NewSpotRestClient("", "").NewExchangeInfo().Do())
	if err != nil {
		return err
	}
	futureRes, err := requireExchangeInfoResult(binance.NewFutureRestClient("", "").NewExchangeInfo().Do())
	if err != nil {
		return err
	}
	swapRes, err := requireExchangeInfoResult(binance.NewSwapRestClient("", "").NewExchangeInfo().Do())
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
	for _, v := range swapRes.Symbols {
		newSymbol := v
		swapSymbolMap.Store(v.Symbol, &newSymbol)
	}
	b.cache.publish(func() {
		b.spotSymbolMap = spotSymbolMap
		b.futureSymbolMap = futureSymbolMap
		b.swapSymbolMap = swapSymbolMap
		b.spotExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		b.futureExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		b.swapExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	})
	return nil
}

func (b *BinanceExchangeInfo) Refresh() error {
	return b.cache.refresh(b.loadExchangeInfo)
}

func (b *BinanceExchangeInfo) currentSymbolMaps() (
	*MySyncMap[string, *mybinanceapi.SpotExchangeInfoResSymbol],
	*MySyncMap[string, *mybinanceapi.FutureExchangeInfoResSymbol],
	*MySyncMap[string, *mybinanceapi.SwapExchangeInfoResSymbol],
) {
	var spotSymbolMap *MySyncMap[string, *mybinanceapi.SpotExchangeInfoResSymbol]
	var futureSymbolMap *MySyncMap[string, *mybinanceapi.FutureExchangeInfoResSymbol]
	var swapSymbolMap *MySyncMap[string, *mybinanceapi.SwapExchangeInfoResSymbol]
	b.cache.snapshot(func() {
		spotSymbolMap = b.spotSymbolMap
		futureSymbolMap = b.futureSymbolMap
		swapSymbolMap = b.swapSymbolMap
	})
	return spotSymbolMap, futureSymbolMap, swapSymbolMap
}

func (b *BinanceExchangeInfo) GetSymbolInfo(accountType string, symbol string) (TradeSymbolInfo, error) {
	if err := b.cache.ensureLoaded(b.loadExchangeInfo); err != nil {
		return nil, err
	}
	spotSymbolMap, futureSymbolMap, swapSymbolMap := b.currentSymbolMaps()
	if spotSymbolMap == nil || futureSymbolMap == nil || swapSymbolMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	return b.lookupSymbolInfo(accountType, symbol, spotSymbolMap, futureSymbolMap, swapSymbolMap)
}

func (b *BinanceExchangeInfo) lookupSymbolInfo(
	accountType string,
	symbol string,
	spotSymbolMap *MySyncMap[string, *mybinanceapi.SpotExchangeInfoResSymbol],
	futureSymbolMap *MySyncMap[string, *mybinanceapi.FutureExchangeInfoResSymbol],
	swapSymbolMap *MySyncMap[string, *mybinanceapi.SwapExchangeInfoResSymbol],
) (TradeSymbolInfo, error) {
	var pricePrecision, amtPrecision, maxOrderNum int
	var tickSize, minPrice, maxPrice = "0", "0", "0"
	var lotSize, minAmt, maxLmtAmt, maxMktAmt = "0", "0", "0", "0"
	var minNotional = "0"
	var baseCoin, quoteCoin string
	var isTrading, isContract, isContractAmt bool
	var contractSize, contractCoin, contractType = "0", "", ""
	var minLeverage, maxLeverage, stepLeverage = "0", "0", "0"
	switch BinanceAccountType(accountType) {
	case BN_AC_SPOT:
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
				maxOrderNum = int(m["maxNumOrders"].(float64))
			case "NOTIONAL":
				minNotional = m["minNotional"].(string)
			default:
				continue
			}
		}
	case BN_AC_FUTURE:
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
	case BN_AC_SWAP:
		v, ok := swapSymbolMap.Load(symbol)
		if !ok || v == nil {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = v.QuoteAsset, v.BaseAsset
		isTrading, isContract, isContractAmt = v.ContractStatus == "TRADING", true, true
		contractSize = strconv.FormatInt(v.ContractSize, 10)
		contractCoin = v.QuoteAsset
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
	return &binanceSymbolInfo{symbolInfo: symbolInfo{
		symbolInfoStruct: symbolInfoStruct{
			Exchange:      BINANCE_NAME.String(),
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

func (b *BinanceExchangeInfo) GetAllSymbolInfo(accountType string) ([]TradeSymbolInfo, error) {
	if err := b.cache.ensureLoaded(b.loadExchangeInfo); err != nil {
		return nil, err
	}
	spotSymbolMap, futureSymbolMap, swapSymbolMap := b.currentSymbolMaps()
	if spotSymbolMap == nil || futureSymbolMap == nil || swapSymbolMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}

	switch BinanceAccountType(accountType) {
	case BN_AC_SPOT:
		return collectSymbolInfos(spotSymbolMap, func(symbol string, _ *mybinanceapi.SpotExchangeInfoResSymbol) (TradeSymbolInfo, error) {
			return b.lookupSymbolInfo(accountType, symbol, spotSymbolMap, futureSymbolMap, swapSymbolMap)
		})
	case BN_AC_FUTURE:
		return collectSymbolInfos(futureSymbolMap, func(symbol string, _ *mybinanceapi.FutureExchangeInfoResSymbol) (TradeSymbolInfo, error) {
			return b.lookupSymbolInfo(accountType, symbol, spotSymbolMap, futureSymbolMap, swapSymbolMap)
		})
	case BN_AC_SWAP:
		return collectSymbolInfos(swapSymbolMap, func(symbol string, _ *mybinanceapi.SwapExchangeInfoResSymbol) (TradeSymbolInfo, error) {
			return b.lookupSymbolInfo(accountType, symbol, spotSymbolMap, futureSymbolMap, swapSymbolMap)
		})
	default:
		return nil, ErrorAccountType
	}
}
