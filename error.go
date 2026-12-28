package mytrade

import "errors"

var (
	ErrorSymbolNotFound          = errors.New("symbol not found")
	ErrorAccountType             = errors.New("account type error")
	ErrorExchangeInfoNotReady    = errors.New("exchange info snapshot is not ready")
	ErrorExchangeInfoResponseNil = errors.New("exchange info response is nil")
	ErrorInvalidParam            = errors.New("invalid param")
	ErrorNotSupport              = errors.New("not support")
	ErrorOrderNotFound           = errors.New("order not found")
	ErrorPositionNotFound        = errors.New("position not found")
)

func ErrorInvalid(paramName string) error {
	return errors.New("invalid " + paramName)
}
