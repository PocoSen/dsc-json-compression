package factory

import (
	"DSC_Middleware_Core/transport/config"
	"crypto/tls"
	"net"
	"net/http"
	"time"
)

// HTTPClientFactory 创建HTTP客户端
func HTTPClientFactory(cfg config.HTTPConfig) (*http.Client, error) {
	// 设置默认值
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 // 默认30秒超时
	}

	// 创建自定义Transport
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: time.Duration(cfg.Timeout) * time.Second,
		}).DialContext,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // 根据实际情况调整
		},
	}

	// 创建带有重试机制的客户端
	client := &http.Client{
		Transport: transport,
		Timeout:   time.Duration(cfg.Timeout) * time.Second,
	}

	// 如果需要可以添加重试中间件
	if cfg.RetryPolicy.Retries > 0 {
		client.Transport = NewRetryRoundTripper(
			client.Transport,
			cfg.RetryPolicy.Retries,
			time.Duration(cfg.RetryPolicy.Delay)*time.Second,
		)
	}

	return client, nil
}

// RetryRoundTripper 实现重试逻辑
type RetryRoundTripper struct {
	rt         http.RoundTripper
	maxRetries int
	retryDelay time.Duration
}

func NewRetryRoundTripper(rt http.RoundTripper, retries int, delay time.Duration) *RetryRoundTripper {
	return &RetryRoundTripper{
		rt:         rt,
		maxRetries: retries,
		retryDelay: delay,
	}
}

func (r *RetryRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	var resp *http.Response
	var err error

	for i := 0; i <= r.maxRetries; i++ {
		resp, err = r.rt.RoundTrip(req)
		if err == nil && resp.StatusCode < 500 {
			return resp, nil
		}

		if i < r.maxRetries {
			time.Sleep(r.retryDelay)
		}
	}
	return resp, err
}
