package mytrade

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Hongssd/mygateapi"
	"github.com/shopspring/decimal"
)

type GateExchangeInfo struct {
	ExchangeBase
	cache                      exchangeInfoCache
	spotSymbolMap              *MySyncMap[string, *mygateapi.PublicRestSpotCurrencyPairCommon]
	futuresSymbolMap           *MySyncMap[string, *mygateapi.ContractCommon]
	deliverySymbolMap          *MySyncMap[string, *mygateapi.DeliveryContractCommon]
	spotIsolatedMarginLeverage *MySyncMap[string, decimal.Decimal]

	spotExchangeInfoMap     *MySyncMap[string, TradeSymbolInfo]
	futuresExchangeInfoMap  *MySyncMap[string, TradeSymbolInfo]
	deliveryExchangeInfoMap *MySyncMap[string, TradeSymbolInfo]
}

type gateSymbolInfo struct {
	symbolInfo
}

func (e *GateExchangeInfo) loadExchangeInfo() error {
	spotSymbolMap := GetPointer(NewMySyncMap[string, *mygateapi.PublicRestSpotCurrencyPairCommon]())
	futuresSymbolMap := GetPointer(NewMySyncMap[string, *mygateapi.ContractCommon]())
	deliverySymbolMap := GetPointer(NewMySyncMap[string, *mygateapi.DeliveryContractCommon]())
	spotIsolatedMarginLeverage := GetPointer(NewMySyncMap[string, decimal.Decimal]())

	var err error
	spotRes, err := requireExchangeInfoResult(mygateapi.NewRestClient("", "").PublicRestClient().
		NewPublicRestCurrencyPairsAll().Do())
	if err != nil {
		return err
	}

	spotMarginRes, err := requireExchangeInfoResult(mygateapi.NewRestClient("", "").PublicRestClient().
		NewPublicRestMarginUniCurrencyPairs().Do())
	if err != nil {
		return err
	}

	for _, v := range spotMarginRes.Data {
		leverage, parseErr := parseGateMarginLeverage(v.CurrencyPair, v.Leverage)
		if parseErr != nil {
			return parseErr
		}
		spotIsolatedMarginLeverage.Store(v.CurrencyPair, leverage)
	}

	futuresRes, err := requireExchangeInfoResult(mygateapi.NewRestClient("", "").PublicRestClient().
		NewPublicRestFuturesSettleContracts().Settle("usdt").Do())
	if err != nil {
		return err
	}

	deliveryRes, err := requireExchangeInfoResult(mygateapi.NewRestClient("", "").PublicRestClient().
		NewPublicRestDeliverySettleContracts().Settle("usdt").Do())
	if err != nil {
		return err
	}

	for _, v := range spotRes.Data {
		newSymbol := v
		spotSymbolMap.Store(v.ID, &newSymbol)
	}
	for _, v := range deliveryRes.Data {
		newSymbol := v
		deliverySymbolMap.Store(v.Name, &newSymbol)
	}
	for _, v := range futuresRes.Data {
		newSymbol := v
		futuresSymbolMap.Store(v.Name, &newSymbol)
	}
	e.cache.publish(func() {
		e.spotSymbolMap = spotSymbolMap
		e.futuresSymbolMap = futuresSymbolMap
		e.deliverySymbolMap = deliverySymbolMap
		e.spotIsolatedMarginLeverage = spotIsolatedMarginLeverage
		e.spotExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		e.deliveryExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
		e.futuresExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	})
	return nil
}

func parseGateMarginLeverage(pair, raw string) (decimal.Decimal, error) {
	leverage, err := decimal.NewFromString(strings.TrimSpace(raw))
	if err != nil {
		return decimal.Zero, fmt.Errorf("gate isolated margin leverage %s: %w", pair, err)
	}
	return leverage, nil
}

func (e *GateExchangeInfo) Refresh() error {
	return e.cache.refresh(e.loadExchangeInfo)
}

func (e *GateExchangeInfo) currentSymbolMaps() (
	*MySyncMap[string, *mygateapi.PublicRestSpotCurrencyPairCommon],
	*MySyncMap[string, *mygateapi.ContractCommon],
	*MySyncMap[string, *mygateapi.DeliveryContractCommon],
	*MySyncMap[string, decimal.Decimal],
) {
	var spotSymbolMap *MySyncMap[string, *mygateapi.PublicRestSpotCurrencyPairCommon]
	var futuresSymbolMap *MySyncMap[string, *mygateapi.ContractCommon]
	var deliverySymbolMap *MySyncMap[string, *mygateapi.DeliveryContractCommon]
	var spotIsolatedMarginLeverage *MySyncMap[string, decimal.Decimal]
	e.cache.snapshot(func() {
		spotSymbolMap = e.spotSymbolMap
		futuresSymbolMap = e.futuresSymbolMap
		deliverySymbolMap = e.deliverySymbolMap
		spotIsolatedMarginLeverage = e.spotIsolatedMarginLeverage
	})
	return spotSymbolMap, futuresSymbolMap, deliverySymbolMap, spotIsolatedMarginLeverage
}

func (e *GateExchangeInfo) GetSymbolInfo(accountType string, symbol string) (TradeSymbolInfo, error) {
	if err := e.cache.ensureLoaded(e.loadExchangeInfo); err != nil {
		return nil, err
	}
	spotSymbolMap, futuresSymbolMap, deliverySymbolMap, spotIsolatedMarginLeverage := e.currentSymbolMaps()
	if spotSymbolMap == nil || futuresSymbolMap == nil || deliverySymbolMap == nil || spotIsolatedMarginLeverage == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	return e.lookupSymbolInfo(accountType, symbol, spotSymbolMap, futuresSymbolMap, deliverySymbolMap, spotIsolatedMarginLeverage)
}

func (e *GateExchangeInfo) lookupSymbolInfo(
	accountType string,
	symbol string,
	spotSymbolMap *MySyncMap[string, *mygateapi.PublicRestSpotCurrencyPairCommon],
	futuresSymbolMap *MySyncMap[string, *mygateapi.ContractCommon],
	deliverySymbolMap *MySyncMap[string, *mygateapi.DeliveryContractCommon],
	spotIsolatedMarginLeverage *MySyncMap[string, decimal.Decimal],
) (TradeSymbolInfo, error) {
	var pricePrecision, amtPrecision, maxOrderNum int
	var tickSize, minPrice, maxPrice = "0", "0", "0"
	var lotSize, minAmt, maxLmtAmt, maxMktAmt = "0", "0", "0", "0"
	var minNotional = "0"
	var baseCoin, quoteCoin string
	var isContract, isContractAmt bool
	var contractSize, contractCoin, contractType = "0", "", ""
	var minLeverage, maxLeverage, stepLeverage = "0", "0", "0"

	var isTrading bool

	switch GateAccountType(accountType) {
	case GATE_ACCOUNT_TYPE_SPOT:
		v, ok := spotSymbolMap.Load(symbol)
		if !ok || v == nil {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = v.Base, v.Quote
		isContract, isContractAmt = false, false
		contractSize, contractCoin = "0", ""
		if isolatedMarginLeverage, ok := spotIsolatedMarginLeverage.Load(symbol); ok {
			minLeverage, maxLeverage = isolatedMarginLeverage.String(), isolatedMarginLeverage.String()
		}

		pricePrecision = v.Precision
		tickSize = getSizeFromPrecision(v.Precision)
		amtPrecision = v.AmountPrecision
		lotSize = getSizeFromPrecision(v.AmountPrecision)
		if v.MinBaseAmount != "null" && v.MinBaseAmount != "" {
			minAmt = v.MinBaseAmount
		}
		if v.MinQuoteAmount != "null" && v.MinQuoteAmount != "" {
			minNotional = v.MinQuoteAmount
		}

		if v.MaxBaseAmount != "null" && v.MaxBaseAmount != "" {
			maxMktAmt = v.MaxBaseAmount
			maxLmtAmt = v.MaxBaseAmount
		}
		if v.TradeStatus == "tradable" {
			isTrading = true
		}

	case GATE_ACCOUNT_TYPE_FUTURES:
		v, ok := futuresSymbolMap.Load(symbol)
		if !ok || v == nil {
			return nil, ErrorSymbolNotFound
		}
		sp := strings.Split(v.Name, "_")
		if len(sp) != 2 {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = sp[0], sp[1]
		isContract, isContractAmt = true, true
		contractSize = v.QuantoMultiplier
		if v.Type == "direct" {
			//正向合约
			contractCoin = baseCoin
		} else {
			//反向合约
			contractCoin = quoteCoin
		}
		minLeverage, maxLeverage, stepLeverage = v.LeverageMin, v.LeverageMax, "1"
		contractType = v.Type

		markPrice, _ := decimal.NewFromString(v.MarkPrice)
		priceDeviate, _ := decimal.NewFromString(v.OrderPriceDeviate)

		minPrice = markPrice.Sub(markPrice.Mul(priceDeviate)).String()
		maxPrice = markPrice.Add(markPrice.Mul(priceDeviate)).String()

		pricePrecision = countDecimalPlaces(v.OrderPriceRound)
		tickSize = v.OrderPriceRound
		amtPrecision = countDecimalPlaces(strconv.FormatInt(v.OrderSizeMin, 10))
		lotSize = strconv.FormatInt(v.OrderSizeMin, 10)

		minAmt = strconv.FormatInt(v.OrderSizeMin, 10)

		maxMktAmt = strconv.FormatInt(v.OrderSizeMax, 10)
		maxLmtAmt = strconv.FormatInt(v.OrderSizeMax, 10)

		isTrading = true
	case GATE_ACCOUNT_TYPE_DELIVERY:
		v, ok := deliverySymbolMap.Load(symbol)
		if !ok || v == nil {
			return nil, ErrorSymbolNotFound
		}
		sp := strings.Split(v.Underlying, "_")
		if len(sp) != 2 {
			return nil, ErrorSymbolNotFound
		}
		baseCoin, quoteCoin = sp[0], sp[1]
		isContract, isContractAmt = true, true
		contractSize = v.QuantoMultiplier
		if v.Type == "direct" {
			//正向合约
			contractCoin = baseCoin
		} else {
			//反向合约
			contractCoin = quoteCoin
		}
		minLeverage, maxLeverage, stepLeverage = v.LeverageMin, v.LeverageMax, "1"
		contractType = v.Type

		markPrice, _ := decimal.NewFromString(v.MarkPrice)
		priceDeviate, _ := decimal.NewFromString(v.OrderPriceDeviate)

		minPrice = markPrice.Sub(markPrice.Mul(priceDeviate)).String()
		maxPrice = markPrice.Add(markPrice.Mul(priceDeviate)).String()

		pricePrecision = countDecimalPlaces(v.OrderPriceRound)
		tickSize = v.OrderPriceRound
		amtPrecision = countDecimalPlaces(strconv.FormatInt(v.OrderSizeMin, 10))
		lotSize = strconv.FormatInt(v.OrderSizeMin, 10)

		minAmt = strconv.FormatInt(v.OrderSizeMin, 10)

		maxMktAmt = strconv.FormatInt(v.OrderSizeMax, 10)
		maxLmtAmt = strconv.FormatInt(v.OrderSizeMax, 10)

		isTrading = true
	default:
		return nil, ErrorAccountType
	}

	return &gateSymbolInfo{symbolInfo: symbolInfo{
		symbolInfoStruct: symbolInfoStruct{
			Exchange:      GATE_NAME.String(),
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

func (e *GateExchangeInfo) GetAllSymbolInfo(accountType string) ([]TradeSymbolInfo, error) {
	if err := e.cache.ensureLoaded(e.loadExchangeInfo); err != nil {
		return nil, err
	}
	spotSymbolMap, futuresSymbolMap, deliverySymbolMap, spotIsolatedMarginLeverage := e.currentSymbolMaps()
	if spotSymbolMap == nil || futuresSymbolMap == nil || deliverySymbolMap == nil || spotIsolatedMarginLeverage == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	switch GateAccountType(accountType) {
	case GATE_ACCOUNT_TYPE_SPOT:
		return collectSymbolInfos(spotSymbolMap, func(symbol string, _ *mygateapi.PublicRestSpotCurrencyPairCommon) (TradeSymbolInfo, error) {
			return e.lookupSymbolInfo(accountType, symbol, spotSymbolMap, futuresSymbolMap, deliverySymbolMap, spotIsolatedMarginLeverage)
		})
	case GATE_ACCOUNT_TYPE_FUTURES:
		return collectSymbolInfos(futuresSymbolMap, func(symbol string, _ *mygateapi.ContractCommon) (TradeSymbolInfo, error) {
			return e.lookupSymbolInfo(accountType, symbol, spotSymbolMap, futuresSymbolMap, deliverySymbolMap, spotIsolatedMarginLeverage)
		})
	case GATE_ACCOUNT_TYPE_DELIVERY:
		return collectSymbolInfos(deliverySymbolMap, func(symbol string, _ *mygateapi.DeliveryContractCommon) (TradeSymbolInfo, error) {
			return e.lookupSymbolInfo(accountType, symbol, spotSymbolMap, futuresSymbolMap, deliverySymbolMap, spotIsolatedMarginLeverage)
		})
	default:
		return nil, ErrorAccountType
	}
}
