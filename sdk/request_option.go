package sdk

import (
	"io"

	"resty.dev/v3"
)

// RequestOption 用于单次请求级别的配置，如覆盖 on-behalf-of header。
type RequestOption func(*resty.Request)

// WithRequestOnBehalfOf 返回一个 RequestOption，为单次请求设置 x-on-behalf-of header。
func WithRequestOnBehalfOf(accountID string) RequestOption {
	return func(r *resty.Request) {
		r.SetHeader("x-on-behalf-of", accountID)
	}
}

// WithRequestHeader sets a custom HTTP header for a single request.
// WithRequestHeader 为单次请求设置自定义 HTTP header。
func WithRequestHeader(key, value string) RequestOption {
	return func(r *resty.Request) {
		r.SetHeader(key, value)
	}
}

// WithRequestFormFile attaches a multipart file field to a single request (for file upload endpoints).
// WithRequestFormFile 为单次请求附加 multipart 文件字段（用于文件上传类端点）。
func WithRequestFormFile(fieldName, fileName string, reader io.Reader) RequestOption {
	return func(r *resty.Request) {
		r.SetFileReader(fieldName, fileName, reader)
	}
}

// WithRequestFormField attaches a multipart form field to a single request.
// WithRequestFormField 为单次请求附加 multipart 表单字段。
func WithRequestFormField(key, value string) RequestOption {
	return func(r *resty.Request) {
		r.SetFormData(map[string]string{key: value})
	}
}
