package proxy

import (
	"net"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/net/proxy"
)

// NewHTTPClient 根据代理配置创建 HTTP 客户端
func NewHTTPClient(proxyType, proxyAddr string) *http.Client {
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:  15 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
	}

	switch proxyType {
	case "http":
		if proxyAddr != "" {
			proxyURL, err := url.Parse("http://" + proxyAddr)
			if err == nil {
				transport.Proxy = http.ProxyURL(proxyURL)
			}
		}
	case "socks5":
		if proxyAddr != "" {
			dialer, err := proxy.SOCKS5("tcp", proxyAddr, nil, proxy.Direct)
			if err == nil {
				transport.DialContext = nil
				transport.Dial = dialer.Dial
			}
		}
	}

	return &http.Client{
		Transport: transport,
		Timeout:   120 * time.Second,
	}
}
