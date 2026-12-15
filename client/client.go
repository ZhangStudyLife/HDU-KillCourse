package client

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"syscall"
	"time"

	"github.com/cr4n5/HDU-KillCourse/config"
	"github.com/cr4n5/HDU-KillCourse/vars"
	"golang.org/x/net/publicsuffix"
)

type ClientBodyConfig struct {
	XkkzId map[string]string
	Ccdm   string
	BhId   string
	JgId   string
	Xsbj   string
	Xz     string
	Mzm    string
	Xslbdm string
	Xbm    string
	ZyfxId string
	XqhId  string
}

// Client 客户端结构体
type Client struct {
	client           *http.Client
	ctx              context.Context
	ClientBodyConfig *ClientBodyConfig
	UserAgent        string
	NjdmIDXs         string
	ZyhIDXs          string
}

// NewClient 创建一个新的客户端
func NewClient(cfg *config.Config) *Client {
	// 创建一个cookie jar
	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	userAgent := vars.DefaultUserAgent()
	if cfg != nil && cfg.UserAgent != "" {
		userAgent = cfg.UserAgent
	}
	return &Client{
		ctx: context.Background(),
		client: &http.Client{
			Timeout:   25 * time.Second,
			Transport: transport(),
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				// CAS 注册的服务标识使用 http，实际携带票据的回调只允许走 HTTPS。
				if req.Method == "GET" && req.URL.Scheme == "http" && req.URL.Host == "newjw.hdu.edu.cn" && req.URL.Path == "/sso/driot4login" {
					req.URL.Scheme = "https"
				}
				if len(via) >= 10 || req.URL.Scheme != "https" || req.Method != "GET" {
					return errors.New("拒绝重定向")
				}
				return nil
			},
			Jar: jar,
		},
		UserAgent: userAgent,
	}
}

func transport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.DialContext = (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	t.MaxIdleConns = 8
	t.MaxIdleConnsPerHost = 4
	t.MaxConnsPerHost = 6
	t.TLSHandshakeTimeout = 6 * time.Second
	return t
}
func (c *Client) WithContext(ctx context.Context) *Client {
	copy := *c
	copy.ctx = ctx
	return &copy
}
func (c *Client) Close() { c.client.CloseIdleConnections() }
func (c *Client) Get(url string, headers map[string]string) ([]byte, int, error) {
	return c.request("GET", url, "", headers)
}
func (c *Client) Post(url, form string, headers map[string]string) ([]byte, int, error) {
	return c.request("POST", url, form, headers)
}
func (c *Client) request(method, url, form string, headers map[string]string) ([]byte, int, error) {
	ctx := c.ctx
	safeRead := method == "GET" && !strings.Contains(url, "/sso/") && !strings.Contains(url, "service=") && !strings.Contains(url, "qrlogin")
	if strings.Contains(url, "/qrlogin/scan/") {
		copy := *c.client
		copy.Timeout = 2 * time.Minute
		local := *c
		local.client = &copy
		c = &local
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(form))
		if err != nil {
			return nil, 0, err
		}
		if method == "POST" {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		req.Header.Set("User-Agent", c.UserAgent)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := c.client.Do(req)
		if err == nil {
			const limit = 32 << 20
			b, e := io.ReadAll(io.LimitReader(resp.Body, limit+1))
			resp.Body.Close()
			if len(b) > limit {
				return nil, resp.StatusCode, errors.New("响应过大")
			}
			if resp.StatusCode >= 400 {
				return nil, resp.StatusCode, errors.New(resp.Status)
			}
			return b, resp.StatusCode, e
		}
		var ne net.Error
		retryable := errors.Is(err, io.EOF) || errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.ECONNREFUSED) || (errors.As(err, &ne) && ne.Timeout())
		if !safeRead || attempt > 0 || !retryable {
			return nil, 0, err
		}
		select {
		case <-ctx.Done():
			return nil, 0, ctx.Err()
		case <-time.After(600 * time.Millisecond):
		}
	}
}
