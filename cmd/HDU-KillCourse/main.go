package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/cr4n5/HDU-KillCourse/config"
	"github.com/cr4n5/HDU-KillCourse/log"
	"github.com/cr4n5/HDU-KillCourse/util"
	"golang.org/x/term"
)

//go:embed index.html
var page []byte

func (a *app) handler(host, key string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if host != "" {
			if r.Host != host {
				w.WriteHeader(403)
				return
			}
			if r.URL.Path == "/" && r.Method == "GET" {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Write(page)
				return
			}
			if r.Header.Get("Origin") != "http://"+host || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+key)) != 1 {
				w.WriteHeader(403)
				return
			}
		}
		if r.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		var in input
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF {
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(a.call(strings.TrimPrefix(r.URL.Path, "/"), in))
	})
}

func serve(headless bool) error {
	local, e := listenLocal()
	if e != nil {
		return e
	}
	defer local.Close()
	cfg, e := config.Load()
	if e != nil {
		return errors.New("无法加载 config.json，请检查格式与权限")
	}
	a := &app{cfg: cfg}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	var servers []*http.Server
	start := func(l net.Listener, host, key string) {
		s := &http.Server{Handler: a.handler(host, key), ReadTimeout: 5 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
		servers = append(servers, s)
		go func() {
			if err := s.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
				cancel()
			}
		}()
	}
	if !headless {
		l, e := net.Listen("tcp4", "127.0.0.1:0")
		if e != nil {
			return e
		}
		secret := make([]byte, 32)
		if _, e = rand.Read(secret); e != nil {
			l.Close()
			return e
		}
		key := base64.RawURLEncoding.EncodeToString(secret)
		host := l.Addr().String()
		start(l, host, key)
		fmt.Printf("请在本机打开以下临时链接，请勿分享：\nhttp://%s/#%s\n", host, key)
	}
	start(local, "", "")
	log.Info("本地服务就绪")
	<-ctx.Done()
	for _, s := range servers {
		s.Close()
	}
	a.stop(true)
	return nil
}

func rpc(action string, in input) (result, error) {
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) { return dialLocal(ctx) }, DisableKeepAlives: true}
	c := http.Client{Transport: tr, Timeout: 35 * time.Second}
	body, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	r, err := c.Post("http://local/"+action, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("本机服务未响应，请先启动 hdu")
	}
	defer r.Body.Close()
	if action == "config" {
		var data map[string]json.RawMessage
		if json.NewDecoder(r.Body).Decode(&data) != nil || data["config"] == nil {
			return nil, errors.New("配置响应异常")
		}
		return result{"config": data["config"]}, nil
	}
	var out result
	if json.NewDecoder(r.Body).Decode(&out) != nil {
		return nil, errors.New("本地响应异常")
	}
	return out, nil
}

func loginQR() error {
	var previous string
	for {
		state, e := rpc("status", input{})
		if e != nil {
			return e
		}
		if state["task"] != "login" {
			if state["authenticated"] == true {
				return nil
			}
			if msg, ok := state["last_error"].(string); ok {
				return errors.New(msg)
			}
			return errors.New("登录未完成")
		}
		qr, e := rpc("qr", input{})
		if e != nil {
			return e
		}
		if image, ok := qr["image"].(string); ok && image != previous {
			previous = image
			data, e := base64.StdEncoding.DecodeString(image)
			if e != nil {
				return e
			}
			code, e := util.QrCodeDecode(data)
			if e != nil {
				return e
			}
			if e = util.QrCodePrint(code); e != nil {
				return e
			}
		}
		time.Sleep(time.Second)
	}
}

func command(args []string) (result, error) {
	if len(args) == 0 || args[0] == "serve" {
		if len(args) > 2 || len(args) == 2 && args[1] != "--headless" {
			return nil, errors.New("hdu serve [--headless]")
		}
		return nil, serve(len(args) == 2)
	}
	action := args[0]
	var in input
	switch action {
	case "login":
		if len(args) == 1 {
			state, e := rpc("status", input{})
			if e != nil {
				return nil, e
			}
			if state["task"] == "login" {
				return result{"accepted": true}, nil
			}
		}
		if len(args) == 3 && (args[1] == "cas" || args[1] == "newjw") {
			in.Method = args[1]
			in.Username = args[2]
			fmt.Fprint(os.Stderr, "密码：")
			b, e := term.ReadPassword(int(os.Stdin.Fd()))
			if e != nil {
				return nil, e
			}
			in.Password = string(b)
		} else if len(args) > 1 {
			return nil, errors.New("hdu login [cas|newjw 学号]")
		}
	case "start":
		if len(args) == 2 && args[1] == "--smtp" {
			fmt.Fprint(os.Stderr, "邮件授权码：")
			b, e := term.ReadPassword(int(os.Stdin.Fd()))
			if e != nil {
				return nil, e
			}
			in.SMTP = string(b)
		} else if len(args) > 1 {
			return nil, errors.New("hdu start [--smtp]")
		}
	case "save":
		data, e := io.ReadAll(io.LimitReader(os.Stdin, (1<<20)+1))
		if e != nil || len(data) > 1<<20 || json.Unmarshal(data, &in.Config) != nil {
			return nil, errors.New("请从标准输入提供配置 JSON")
		}
	case "schedule", "status", "doctor", "config", "courses", "logout", "stop", "refresh":
		if len(args) != 1 {
			return nil, errors.New("参数错误")
		}
	default:
		return nil, errors.New("hdu serve --headless | login | status | config | save | schedule | courses | refresh | start | stop | doctor | logout [--json]")
	}
	return rpc(action, in)
}

func main() {
	args := os.Args[1:]
	machine := len(args) > 0 && args[len(args)-1] == "--json"
	if machine {
		args = args[:len(args)-1]
	}
	out, err := command(args)
	if err == nil && !machine && len(args) > 0 && args[0] == "login" && out["accepted"] == true {
		err = loginQR()
		out = result{"authenticated": err == nil}
	}
	if err != nil {
		out = failure(err.Error())
	}
	if out != nil {
		enc := json.NewEncoder(os.Stdout)
		if !machine {
			enc.SetIndent("", "  ")
		}
		enc.Encode(out)
		if out["error"] != nil {
			os.Exit(1)
		}
	}
}
