package checkout

import "github.com/hakur/airwallex/sdk"

// Service provides access to the Checkout Sessions API.
// Service 提供收银台会话（Checkout Sessions）API 的访问。
type Service struct {
	doer sdk.Doer
}

// New creates a new Checkout service instance.
// New 创建 Checkout 服务实例。
func New(doer sdk.Doer) *Service {
	return &Service{doer: doer}
}
