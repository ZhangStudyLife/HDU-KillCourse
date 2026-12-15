package client

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
)

// CAS 的 service 参数按学校注册值传递，实际网络请求仅通过 HTTPS 发送。
// 错误可直接展示，不能包含跳转 URL、票据或响应正文。
func (c *Client) CasLoginNewjw() error {
	const entry = "https://sso.hdu.edu.cn/login?service=http://newjw.hdu.edu.cn/sso/driot4login"
	stage := "统一认证签发教务票据"
	var denied string
	// 共享现有会话和连接池，跳转策略只作用于本次登录。
	session := *c.client
	session.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		switch {
		case len(via) >= 10:
			denied = "跳转次数过多"
		case req.Method != "GET" || req.URL.User != nil:
			denied = "不支持的跳转方式"
		default:
			switch req.URL.Host {
			case "newjw.hdu.edu.cn":
				if req.URL.Scheme == "http" {
					req.URL.Scheme = "https"
				}
				if req.URL.Path == "/sso/driot4login" {
					stage = "教务系统接收登录票据"
				} else {
					stage = "打开教务页面"
				}
			case "sso.hdu.edu.cn", "cas.hdu.edu.cn":
				stage = "统一认证跳转"
			default:
				denied = "已拦截非学校地址"
			}
			if denied == "" && req.URL.Scheme != "https" {
				denied = "已拦截非加密跳转"
			}
		}
		if denied != "" {
			return errors.New(denied)
		}
		req.Header.Del("Referer")
		return nil
	}
	local := *c
	local.client = &session
	_, status, err := local.Get(entry, nil)
	if err == nil {
		return nil
	}
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	var network net.Error
	var reason string
	switch {
	case denied != "":
		reason = denied
	case status >= 400:
		reason = fmt.Sprintf("HTTP %d", status)
	case errors.As(err, &cert):
		reason = "证书验证失败"
	case errors.As(err, &dns):
		reason = "域名解析失败"
	case errors.As(err, &network) && network.Timeout():
		reason = "连接超时"
	default:
		reason = "连接中断或响应异常"
	}
	return fmt.Errorf("%s失败（%s）", stage, reason)
}
