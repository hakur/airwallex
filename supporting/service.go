package supporting

import "github.com/hakur/airwallex/sdk"

// Service provides access to the Supporting API.
// Service 提供 Supporting API 的访问。
type Service struct {
	doer sdk.Doer
	// filesBaseURL 文件上传服务独立域名（为空时使用客户端默认 BaseURL）。
	filesBaseURL string
}

// New creates a new Supporting service instance.
// filesBaseURL 为可选的文件上传服务独立域名（如 https://files.sandbox.airwallex.com）。
// New 创建 Supporting 服务实例。
func New(doer sdk.Doer, filesBaseURL ...string) *Service {
	s := &Service{doer: doer}
	if len(filesBaseURL) > 0 {
		s.filesBaseURL = filesBaseURL[0]
	}
	return s
}
