package client

type RequestOptions struct {
	JSON interface{}

	Body string

	Headers map[string]string
}

type Client interface {
	Request(method, endpoint string, options *RequestOptions) (*Response, error)
}
