package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptrace"
	"strings"
	"sync"
	"time"

	"github.com/cr4n5/HDU-KillCourse/client"
	"github.com/cr4n5/HDU-KillCourse/config"
	"github.com/cr4n5/HDU-KillCourse/log"
	"github.com/cr4n5/HDU-KillCourse/pkg/course"
	"github.com/cr4n5/HDU-KillCourse/pkg/login"
)

type input struct {
	Config                           *config.Config
	Method, Username, Password, SMTP string
}
type app struct {
	sync.Mutex
	cfg              *config.Config
	session          *client.Client
	courses          *client.GetCourseResp
	qr               []byte
	task             string
	cancel           context.CancelFunc
	done             chan struct{}
	stopping         int
	last             any
	latency, connect any
}
type result = map[string]any

func failure(msg string) result { return result{"error": msg} }

func (a *app) reset() {
	if a.session != nil {
		a.session.Close()
	}
	a.session = nil
	a.courses = nil
	a.qr = nil
}

func (a *app) stop(logout bool) result {
	a.Lock()
	if a.done != nil {
		a.stopping++
		a.cancel()
		done := a.done
		a.Unlock()
		<-done
		a.Lock()
		a.stopping--
	}
	if logout {
		a.reset()
		log.Info("已清除本机会话")
	}

	a.Unlock()
	return result{"ok": true}
}

func (a *app) call(action string, in input) result {
	if action == "stop" || action == "logout" {
		return a.stop(action == "logout")
	}
	if action == "doctor" {
		return a.doctor()
	}
	a.Lock()
	defer a.Unlock()
	switch action {
	case "status":
		return result{
			"running": true, "authenticated": a.session != nil, "task": a.task,
			"last_error": a.last, "memory_mb": memoryMB(), "latency_ms": a.latency,
			"connect_ms": a.connect, "logs": log.Lines(),
		}
	case "qr":
		return result{"image": a.qr}
	case "config":
		return result{"config": a.cfg}
	case "courses":
		return result{"courses": a.courses}
	}
	if a.stopping > 0 || a.done != nil {
		return failure("请先停止当前任务")
	}
	switch action {
	case "schedule":
		if a.session == nil {
			return failure("请先登录")
		}
		term := a.cfg.Time
		c := a.session
		a.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		data, err := c.WithContext(ctx).Schedule(term.XueNian, term.XueQi)
		a.Lock()
		if a.session != c {
			return failure("会话已变更")
		}
		if err != nil {
			return failure(err.Error())
		}
		return result{"term": term, "schedule": data}
	case "save":
		if in.Config == nil {
			return failure("请检查学期、教学班编号和选退标记")
		}
		if err := in.Config.Validate(); err != nil {
			return failure(err.Error())
		}
		if config.Save(in.Config) != nil {
			return failure("配置写入失败")
		}
		if a.cfg.Time != in.Config.Time {
			a.courses = nil
		}
		a.cfg = in.Config
		log.Info("配置已保存")
		return result{"ok": true}
	case "login":
		if in.Method != "" && in.Method != "qr" && in.Method != "cas" && in.Method != "newjw" {
			return failure("登录方式无效")
		}
		if (in.Method == "cas" || in.Method == "newjw") && (in.Password == "" || in.Username == "") {
			return failure("请输入账号和密码")
		}
		a.reset()
	case "refresh", "start":
		if a.session == nil {
			return failure("请先登录")
		}
		if err := a.cfg.Validate(); err != nil {
			return failure("请先检查配置")
		}
		if action == "start" {
			if a.cfg.WaitCourse.Enabled == "1" {
				selected := false
				for _, key := range a.cfg.Course.Keys() {
					if flag, _ := a.cfg.Course.Get(key); flag == "1" {
						selected = true
						break
					}
				}
				if !selected {
					return failure("蹲课需要至少一门标记为 1 的课程")
				}
			}
			if len(a.cfg.Course.Keys()) == 0 {
				return failure("请先配置课程")
			}
			if a.cfg.WaitCourse.Enabled == "1" && a.cfg.SmtpEmail.Enabled == "1" && in.SMTP == "" {
				return failure("需要邮件授权码")
			}
		}
	default:
		return failure("未知操作")
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.task = action
	a.cancel = cancel
	a.done = make(chan struct{})
	a.last = nil
	go a.run(ctx, action, in, *a.cfg, a.session, a.courses)
	return result{"accepted": true}
}

func (a *app) run(ctx context.Context, action string, in input, cfg config.Config, session *client.Client, list *client.GetCourseResp) {
	var err error
	defer func() {
		a.Lock()
		defer a.Unlock()
		if ctx.Err() != nil {
			log.Info("任务已停止")
		} else if err != nil {
			a.last = "操作未完成，请核对网络、登录状态和教务结果"
			if action == "refresh" {
				var field *json.UnmarshalTypeError
				switch {
				case strings.Contains(err.Error(), "任务落实查询并未开放"):
					a.last = "教务未开放任务落实查询或当前账号无权限"
				case strings.Contains(err.Error(), "课程目录请求失败"):
					a.last = err.Error()
				case errors.As(err, &field):
					a.last = "课程目录数据类型不匹配 " + field.Field
				default:
					a.last = "未能读取课程目录，请核对教务开放时间和学期"
				}
			}
			if action == "login" {
				a.last = "登录未完成，请检查网络或重新认证"
				var msg login.Message
				if errors.As(err, &msg) {
					a.last = msg.Error()
				}
			}
			if strings.Contains(err.Error(), "可能登录过期") {
				a.reset()
				a.last = "登录过期，请重新登录"
			}
			log.Error(a.last.(string))
		} else {
			if action == "login" {
				a.session = session
			}
			log.Info("操作完成")
		}
		if action == "login" && a.session == nil && session != nil {
			session.Close()
		}
		a.qr = nil
		a.cancel()
		close(a.done)
		a.done = nil
		a.task = ""
	}()
	if action == "login" {
		session = client.NewClient(&cfg)
		c := session.WithContext(ctx)
		switch in.Method {
		case "cas":
			cfg.CasLogin.Username = in.Username
			cfg.CasLogin.Password = in.Password
			err = login.CasPassWordLogin(c, &cfg)
		case "newjw":
			cfg.NewjwLogin.Username = in.Username
			cfg.NewjwLogin.Password = in.Password
			err = login.NewjwLogin(c, &cfg)
		default:
			err = login.CasQrLogin(c, func(b []byte) { a.Lock(); a.qr = b; a.Unlock() })
		}
		return
	}
	c := session.WithContext(ctx)
	if list == nil || action == "refresh" {
		list, err = course.GetCourse(c, &cfg, action == "refresh")
		if err != nil {
			return
		}
		a.Lock()
		a.courses = list
		a.Unlock()
	} else if err = c.GetStuInfo(); err != nil {
		return
	}
	if action == "refresh" || ctx.Err() != nil {
		return
	}
	cfg.SmtpEmail.Password = in.SMTP
	if cfg.WaitCourse.Enabled == "1" {
		err = course.WaitCourse(ctx, c, &cfg, list)
	} else {
		err = course.KillCourse(ctx, c, &cfg, list)
	}
}

func (a *app) doctor() result {
	start := time.Now()
	var connect int64
	var mu sync.Mutex
	trace := &httptrace.ClientTrace{ConnectDone: func(_, _ string, err error) {
		if err == nil {
			mu.Lock()
			connect = time.Since(start).Milliseconds()
			mu.Unlock()
		}
	}}
	req, _ := http.NewRequestWithContext(httptrace.WithClientTrace(context.Background(), trace), "HEAD", "https://newjw.hdu.edu.cn/", nil)
	tr := http.DefaultTransport.(*http.Transport).Clone()
	defer tr.CloseIdleConnections()
	c := http.Client{Transport: tr, Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Do(req)
	a.Lock()
	defer a.Unlock()
	if err != nil {
		a.latency = nil
		a.connect = nil
		msg := "连接失败"
		if errors.Is(err, context.DeadlineExceeded) {
			msg = "连接超时"
		}
		log.Error(msg)
		return failure(msg)
	}
	resp.Body.Close()
	mu.Lock()
	a.connect = connect
	mu.Unlock()
	a.latency = time.Since(start).Milliseconds()
	log.Info("教务站点已响应")
	return result{"http_status": resp.StatusCode, "connect_ms": a.connect, "latency_ms": a.latency}
}
