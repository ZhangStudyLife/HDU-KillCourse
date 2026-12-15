package login

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cr4n5/HDU-KillCourse/client"
	"github.com/cr4n5/HDU-KillCourse/config"
)

// 所有域名均由本地 TLS 测试服务器处理，不连接学校。
func TestCASLogin(t *testing.T) {
	for _, method := range []string{"qr", "password", "unverified", "blocked", "unavailable"} {
		t.Run(method, func(t *testing.T) {
			s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/login":
					if r.URL.Query().Has("service") {
						if _, e := r.Cookie("session"); e != nil {
							t.Error("missing session")
						}
						if r.URL.Query().Get("service") != "http://newjw.hdu.edu.cn/sso/driot4login" {
							t.Error("wrong service")
						}
						http.Redirect(w, r, r.URL.Query().Get("service")+"?ticket=mock", 302)
						return
					}
					if r.Method == "POST" {
						if r.FormValue("execution") != "flow" {
							t.Error("missing flow")
						}
						if method == "password" && (r.FormValue("password") == "" || r.FormValue("password") == "test-password") {
							t.Error("invalid password form")
						}
						if method == "qr" && r.FormValue("type") != "dingDingQr" {
							t.Error("missing QR method")
						}
						http.SetCookie(w, &http.Cookie{Name: "session", Value: "mock", Secure: true})
						return
					}
					io.WriteString(w, `<div id="login-page-flowkey">flow</div><div id="login-croypto">MDEyMzQ1Njc4OWFiY2RlZg==</div>`)
				case "/api/protected/qrlogin/loginid":
					io.WriteString(w, `{"code":200,"data":"test"}`)
				case "/api/public/qrlogin/qrgen/test/dingDingQr":
					io.WriteString(w, "qr")
				case "/api/protected/qrlogin/scan/test":
					io.WriteString(w, `{"code":200,"data":"mock-user"}`)
				case "/sso/driot4login":
					if r.URL.Query().Get("ticket") != "mock" || r.TLS == nil {
						t.Error("invalid callback")
					}
					if method == "blocked" {
						http.Redirect(w, r, "http://invalid.example/?ticket=mock", 302)
						return
					}
					if method == "unavailable" {
						w.WriteHeader(503)
						return
					}
					http.SetCookie(w, &http.Cookie{Name: "edu", Value: "mock", Path: "/", Secure: true})
					http.Redirect(w, r, "http://newjw.hdu.edu.cn/jwglxt/", 302)
				case "/jwglxt/":
					if r.TLS == nil || r.Referer() != "" {
						t.Error("unsafe landing request")
					}
					io.WriteString(w, "<title>本科教学管理服务平台</title>")
				case "/jwglxt/kbcx/xskbcx_cxXsgrkb.html":
					if _, e := r.Cookie("edu"); e != nil {
						t.Error("missing edu session")
					}
					if r.URL.Query().Get("xnm") == "2026" {
						if r.URL.Query().Get("xqm") != "12" {
							t.Error("wrong term")
						}
						io.WriteString(w, `{"kbList":[{"kcmc":"数学","xqjmc":"星期一","jc":"1-2节","zcd":"1-16周","cdmc":"教学楼","xm":"老师"}],"sjkList":[]}`)
						return
					}
					if method == "unverified" {
						io.WriteString(w, "统一身份认证")
						return
					}
					io.WriteString(w, `{"xsxx":{"NJDM_ID":"1","ZYH_ID":"2"}}`)
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
					w.WriteHeader(404)
				}
			}))
			defer s.Close()
			orig := http.DefaultTransport
			tr := s.Client().Transport.(*http.Transport).Clone()
			tr.TLSClientConfig.ServerName = "example.com"
			tr.Proxy = nil
			tr.DialTLSContext = func(ctx context.Context, network, address string) (net.Conn, error) {
				return (&tls.Dialer{Config: tr.TLSClientConfig}).DialContext(ctx, "tcp", s.Listener.Addr().String())
			}
			http.DefaultTransport = tr
			defer func() { http.DefaultTransport = orig }()
			c := client.NewClient(nil)
			defer c.Close()
			var err error
			if method == "password" {
				cfg := &config.Config{CasLogin: config.CasLogin{Username: "example", Password: "test-password"}}
				err = CasPassWordLogin(c, cfg)
			} else {
				var shown bool
				err = CasQrLogin(c, func(b []byte) {
					if string(b) == "qr" {
						shown = true
					}
				})
				if !shown {
					t.Error("QR not displayed")
				}
			}
			if method == "blocked" || method == "unavailable" {
				want := "非学校地址"
				if method == "unavailable" {
					want = "503"
				}
				if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "mock") {
					t.Fatalf("expected safe error, got %v", err)
				}
			} else if method == "unverified" {
				if err == nil || !strings.Contains(err.Error(), "未确认") {
					t.Fatal("invalid session accepted")
				}
			} else if err != nil {
				t.Fatal(err)
			} else {
				schedule, err := c.Schedule("2026", "2")
				if err != nil || len(schedule.Lessons) != 1 || schedule.Lessons[0].Name != "数学" {
					t.Fatalf("schedule: %v %v", schedule, err)
				}
			}
		})
	}
}
