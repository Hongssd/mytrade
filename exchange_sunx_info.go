package mytrade

import (
	"fmt"
	"strings"

	"github.com/Hongssd/mysunxapi"
	"github.com/shopspring/decimal"
)

type sunxContractInfo struct {
	mysunxapi.PublicRestPublicContractInfoResRow
	MinLeverage string `json:"min_leverage"`
	MaxLeverage string `json:"max_leverage"`
	MinVolume   string `json:"min_volume"`
	MaxVolume   string `json:"max_volume"`
}

type SunxExchangeInfo struct {
	ExchangeBase

	cache               exchangeInfoCache
	swapSymbolMap       *MySyncMap[string, *sunxContractInfo]
	swapExchangeInfoMap *MySyncMap[string, TradeSymbolInfo]
}

type sunxSymbolInfo struct {
	symbolInfo
}

const sunxRiskLimitFetchAttempts = 3

type sunxRiskLimitFetcher func(contractCode string) (maxLeverage, minVolume, maxVolume string, err error)

func (i *SunxExchangeInfo) loadExchangeInfo() error {
	swapRes, err := requireExchangeInfoResult(sunx.NewPublicRestClient().NewPublicRestPublicContractInfo().Do())
	if err != nil {
		return err
	}

	swapSymbolMap := GetPointer(NewMySyncMap[string, *sunxContractInfo]())
	skipped := sunxFillSwapSymbolMap(swapSymbolMap, swapRes.Data, fetchSunxContractRiskLimit)
	if i.cache.isLoaded() {
		sunxMergeSkippedContracts(swapSymbolMap, i.currentSwapSymbolMap(), skipped)
	}

	i.cache.publish(func() {
		i.swapSymbolMap = swapSymbolMap
		i.swapExchangeInfoMap = GetPointer(NewMySyncMap[string, TradeSymbolInfo]())
	})

	return nil
}

func fetchSunxContractRiskLimit(contractCode string) (string, string, string, error) {
	riskLimitRes, err := requireExchangeInfoResult(sunx.NewPublicRestClient().NewPublicRestPublicRiskLimit().ContractCode(contractCode).Do())
	if err != nil {
		return "", "", "", err
	}
	if len(riskLimitRes.Data) == 0 {
		return "", "", "", fmt.Errorf("data is empty")
	}
	return riskLimitRes.Data[0].MaxLever, riskLimitRes.Data[0].MinVolume, riskLimitRes.Data[0].MaxVolume, nil
}

func sunxFillSwapSymbolMap(
	dst *MySyncMap[string, *sunxContractInfo],
	rows []mysunxapi.PublicRestPublicContractInfoResRow,
	fetch sunxRiskLimitFetcher,
) []string {
	pending := rows
	for attempt := 0; attempt < sunxRiskLimitFetchAttempts && len(pending) > 0; attempt++ {
		failed := make([]mysunxapi.PublicRestPublicContractInfoResRow, 0)
		for _, v := range pending {
			maxLeverage, minVolume, maxVolume, err := fetch(v.ContractCode)
			if err != nil {
				log.Errorf("[%s] %s", v.ContractCode, err.Error())
				failed = append(failed, v)
				continue
			}
			dst.Store(v.ContractCode, &sunxContractInfo{
				PublicRestPublicContractInfoResRow: v,
				MinLeverage:                        "1",
				MaxLeverage:                        maxLeverage,
				MinVolume:                          minVolume,
				MaxVolume:                          maxVolume,
			})
		}
		pending = failed
	}

	skipped := make([]string, 0, len(pending))
	for _, v := range pending {
		skipped = append(skipped, v.ContractCode)
	}
	return skipped
}

func sunxMergeSkippedContracts(
	dst *MySyncMap[string, *sunxContractInfo],
	old *MySyncMap[string, *sunxContractInfo],
	skipped []string,
) {
	if dst == nil || old == nil {
		return
	}
	for _, code := range skipped {
		if _, ok := dst.Load(code); ok {
			continue
		}
		if v, ok := old.Load(code); ok && v != nil {
			dst.Store(code, v)
		}
	}
}

func (i *SunxExchangeInfo) Refresh() error {
	return i.cache.refresh(i.loadExchangeInfo)
}

func (e *SunxExchangeInfo) currentSwapSymbolMap() *MySyncMap[string, *sunxContractInfo] {
	var swapSymbolMap *MySyncMap[string, *sunxContractInfo]
	e.cache.snapshot(func() {
		swapSymbolMap = e.swapSymbolMap
	})
	return swapSymbolMap
}

func (e *SunxExchangeInfo) GetSymbolInfo(accountType string, symbol string) (TradeSymbolInfo, error) {
	if err := e.cache.ensureLoaded(e.loadExchangeInfo); err != nil {
		return nil, err
	}
	swapSymbolMap := e.currentSwapSymbolMap()
	if swapSymbolMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}
	return e.lookupSymbolInfo(accountType, symbol, swapSymbolMap)
}

func (e *SunxExchangeInfo) lookupSymbolInfo(accountType string, symbol string, swapSymbolMap *MySyncMap[string, *sunxContractInfo]) (TradeSymbolInfo, error) {
	var pricePrecision, amtPrecision, maxOrderNum int
	var tickSize, minPrice, maxPrice = "0", "0", "0"
	var lotSize, minAmt, maxLmtAmt, maxMktAmt = "0", "0", "0", "0"
	var minNotional = "0"
	var baseCoin, quoteCoin string
	var isContract, isContractAmt bool
	var contractSize, contractCoin, contractType = "0", "", ""
	var minLeverage, maxLeverage, stepLeverage = "0", "0", "0"

	var isTrading bool

	switch SunxAccountType(accountType) {
	case SUNX_ACCOUNT_TYPE_SWAP:
		v, ok := swapSymbolMap.Load(symbol)
		if !ok || v == nil {
			return nil, ErrorSymbolNotFound
		}
		splitContractCode := strings.Split(v.ContractCode, "-")
		if len(splitContractCode) == 2 {
			baseCoin, quoteCoin = splitContractCode[0], splitContractCode[1]
		}
		isContract, isContractAmt = true, true
		contractSize = decimal.NewFromFloat(v.ContractSize).String()

		// Sunx 只有正向合约
		contractCoin = baseCoin

		minLeverage, maxLeverage, stepLeverage = v.MinLeverage, v.MaxLeverage, "1"
		contractType = v.ContractType

		// 价格精度
		tickSize = decimal.NewFromFloat(v.PriceTick).String()
		pricePrecision = countDecimalPlaces(tickSize)

		// 下单数量精度
		lotSize = decimal.NewFromFloat(v.ContractSize).String()
		amtPrecision = countDecimalPlaces(lotSize)

		// 最小下单数量
		minAmt = v.MinVolume

		maxMktAmt = v.MaxVolume
		maxLmtAmt = v.MaxVolume

		isTrading = v.ContractStatus == 1
	default:
		return nil, ErrorAccountType
	}

	return &sunxSymbolInfo{symbolInfo: symbolInfo{
		symbolInfoStruct: symbolInfoStruct{
			Exchange:      SUNX_NAME.String(),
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

func (e *SunxExchangeInfo) GetAllSymbolInfo(accountType string) ([]TradeSymbolInfo, error) {
	if err := e.cache.ensureLoaded(e.loadExchangeInfo); err != nil {
		return nil, err
	}
	swapSymbolMap := e.currentSwapSymbolMap()
	if swapSymbolMap == nil {
		return nil, ErrorExchangeInfoNotReady
	}

	switch SunxAccountType(accountType) {
	case SUNX_ACCOUNT_TYPE_SWAP:
		return collectSymbolInfos(swapSymbolMap, func(symbol string, _ *sunxContractInfo) (TradeSymbolInfo, error) {
			return e.lookupSymbolInfo(accountType, symbol, swapSymbolMap)
		})
	default:
		return nil, ErrorAccountType
	}
}
