package mytrade

import (
	"github.com/Hongssd/myokxapi"
)

type OkxExchangeInfo struct {
	ExchangeBase
	cache                  exchangeInfoCache
	spotSymbolMap          *MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]
	swapSymbolMap          *MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]
	futuresSymbolMap       *MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]
	spotExchangeInfoMap    *MySyncMap[string, TradeSymbolInfo]
	swapExchangeInfoMap    *MySyncMap[string, TradeSymbolInfo]
	futuresExchangeInfoMap *MySyncMap[string, TradeSymbolInfo]
}

type okxSymbolInfo struct {
	symbolInfo
}

func (e *OkxExchangeInfo) loadExchangeInfo() error {
	spotSymbolMap := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
	swapSymbolMap := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())
	futuresSymbolMap := GetPointer(NewMySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]())

	var err error
	spotRes, err := requireExchangeInfoResult(okx.NewRestClient("", "", "").PublicRestClient().
		NewPublicRestPublicInstruments().InstType(OKX_AC_SPOT.String()).Do())
	if err != nil {
		return err
	}
	swapRes, err := requireExchangeInfoResult(okx.NewRestClient("", "", "").PublicRestClient().
		NewPublicRestPublicInstruments().InstType(OKX_AC_SWAP.String()).Do())
	if err != nil {
		return err
	}
	futuresRes, err := requireExchangeInfoResult(okx.NewRestClient("", "", "").PublicRestClient().
		NewPublicRestPublicInstruments().InstType(OKX_AC_FUTURES.String()).Do())
	if err != nil {
		return err
	}
	for _, v := range spotRes.Data {
		newSymbol := v
		spotSymbolMap.Store(v.InstId, &newSymbol)
	}
	for _, v := range swapRes.Data {
		newSymbol := v
		swapSymbolMap.Store(v.InstId, &newSymbol)
	}
	for _, v := range futuresRes.Data {
		newSymbol := v
		futuresSymbolMap.Store(v.InstId, &newSymbol)
	}
	e.cache.publish(func() {
		e.spotSymbolMap = spotSymbolMap
		e.swapSymbolMap = swapSymbolMap
		e.futuresSymbolMap = futuresSymbolMap
		e.spotExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		e.swapExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		e.futuresExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	})
	return nil
}

func (e *OkxExchangeInfo) Refresh() error {
	return e.cache.refresh(e.loadExchangeInfo)
}

func (e *OkxExchangeInfo) currentSymbolMaps() (
	*MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow],
	*MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow],
	*MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow],
) {
	var spotSymbolMap *MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]
	var swapSymbolMap *MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]
	var futuresSymbolMap *MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow]
	e.cache.snapshot(func() {
		spotSymbolMap = e.spotSymbolMap
		swapSymbolMap = e.swapSymbolMap
		futuresSymbolMap = e.futuresSymbolMap
	})
	return spotSymbolMap, swapSymbolMap, futuresSymbolMap
}

func (e *OkxExchangeInfo) getSymbolInfoFromMap(symbolMap *MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow], symbol string) (*myokxapi.PublicRestPublicInstrumentsResRow, bool) {
	if symbolMap == nil {
		return nil, false
	}
	if v, ok := symbolMap.Load(symbol); ok && v != nil {
		return v, true
	}
	return nil, false
}

func (e *OkxExchangeInfo) GetSymbolInfo(accountType string, symbol string) (TradeSymbolInfo, error) {
	if err := e.cache.ensureLoaded(e.loadExchangeInfo); err != nil {
		return nil, err
	}
	spotSymbolMap, swapSymbolMap, futuresSymbolMap := e.currentSymbolMaps()
	if spotSymbolMap == nil || swapSymbolMap == nil || futuresSymbolMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	return e.lookupSymbolInfo(accountType, symbol, spotSymbolMap, swapSymbolMap, futuresSymbolMap)
}

func (e *OkxExchangeInfo) lookupSymbolInfo(
	accountType string,
	symbol string,
	spotSymbolMap *MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow],
	swapSymbolMap *MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow],
	futuresSymbolMap *MySyncMap[string, *myokxapi.PublicRestPublicInstrumentsResRow],
) (TradeSymbolInfo, error) {

	var pricePrecision, amtPrecision, maxOrderNum int
	var tickSize, minPrice, maxPrice = "0", "0", "0"
	var lotSize, minAmt, maxLmtAmt, maxMktAmt = "0", "0", "0", "0"
	var minNotional = "0"
	var baseCoin, quoteCoin string
	var isContract, isContractAmt bool
	var contractSize, contractCoin, contractType = "0", "", ""
	var minLeverage, maxLeverage, stepLeverage = "0", "0", "0"
	var v *myokxapi.PublicRestPublicInstrumentsResRow
	var ok bool
	switch OkxAccountType(accountType) {
	case OKX_AC_SPOT:
		v, ok = e.getSymbolInfoFromMap(spotSymbolMap, symbol)
		if !ok {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = v.BaseCcy, v.QuoteCcy
		isContract, isContractAmt = false, false
		contractSize, contractCoin = "0", ""
	case OKX_AC_SWAP:
		v, ok = e.getSymbolInfoFromMap(swapSymbolMap, symbol)
		if !ok {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = v.CtValCcy, v.SettleCcy
		isContract, isContractAmt = true, true
		contractSize, contractCoin = v.CtVal, v.CtValCcy
		minLeverage, maxLeverage, stepLeverage = "1", v.Lever, "0.01"
		contractType = v.CtType
	case OKX_AC_FUTURES:
		v, ok = e.getSymbolInfoFromMap(futuresSymbolMap, symbol)
		if !ok {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = v.CtValCcy, v.SettleCcy
		isContract, isContractAmt = true, true
		contractSize, contractCoin = v.CtVal, v.CtValCcy
		minLeverage, maxLeverage, stepLeverage = "1", v.Lever, "0.01"
		contractType = v.CtType
	default:
		return nil, ErrorAccountType
	}

	pricePrecision = countDecimalPlaces(v.TickSz)
	tickSize = v.TickSz
	amtPrecision = countDecimalPlaces(v.LotSz)
	lotSize = v.LotSz
	minAmt = v.MinSz
	maxLmtAmt = v.MaxLmtSz
	if v.MaxMktSz != "" {
		maxMktAmt = v.MaxMktSz
	}

	return &okxSymbolInfo{symbolInfo: symbolInfo{
		symbolInfoStruct: symbolInfoStruct{
			Exchange:      OKX_NAME.String(),
			AccountType:   v.InstType,
			Symbol:        v.InstId,
			BaseCoin:      baseCoin,
			QuoteCoin:     quoteCoin,
			IsTrading:     v.State == "live",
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

func (e *OkxExchangeInfo) GetAllSymbolInfo(accountType string) ([]TradeSymbolInfo, error) {
	if err := e.cache.ensureLoaded(e.loadExchangeInfo); err != nil {
		return nil, err
	}
	spotSymbolMap, swapSymbolMap, futuresSymbolMap := e.currentSymbolMaps()
	if spotSymbolMap == nil || swapSymbolMap == nil || futuresSymbolMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	switch OkxAccountType(accountType) {
	case OKX_AC_SPOT:
		return collectSymbolInfos(spotSymbolMap, func(symbol string, _ *myokxapi.PublicRestPublicInstrumentsResRow) (TradeSymbolInfo, error) {
			return e.lookupSymbolInfo(accountType, symbol, spotSymbolMap, swapSymbolMap, futuresSymbolMap)
		})
	case OKX_AC_SWAP:
		return collectSymbolInfos(swapSymbolMap, func(symbol string, _ *myokxapi.PublicRestPublicInstrumentsResRow) (TradeSymbolInfo, error) {
			return e.lookupSymbolInfo(accountType, symbol, spotSymbolMap, swapSymbolMap, futuresSymbolMap)
		})
	case OKX_AC_FUTURES:
		return collectSymbolInfos(futuresSymbolMap, func(symbol string, _ *myokxapi.PublicRestPublicInstrumentsResRow) (TradeSymbolInfo, error) {
			return e.lookupSymbolInfo(accountType, symbol, spotSymbolMap, swapSymbolMap, futuresSymbolMap)
		})
	default:
		return nil, ErrorAccountType
	}
}
