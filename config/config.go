package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/iancoleman/orderedmap"
)

// Config 配置文件结构体
type Config struct {
	CasLogin                CasLogin   `json:"-"`
	NewjwLogin              NewjwLogin `json:"-"`
	UserAgent               string     `json:"user_agent"`
	Time                    `json:"time"`
	Course                  *orderedmap.OrderedMap `json:"course"`
	WaitCourse              `json:"wait_course"`
	SmtpEmail               `json:"smtp_email"`
	StartTime               string `json:"start_time"`
	ClientBodyConfigEnabled string `json:"ClientBodyConfigEnabled,omitempty"`
	CrossGradeEnabled       string `json:"CrossGradeEnabled,omitempty"`
}

// CasLogin CAS 登录配置
type CasLogin struct {
	Username string `json:"username"`
	Password string `json:"-"`
}

// NewjwLogin 新教务登录配置
type NewjwLogin struct {
	Username string `json:"username"`
	Password string `json:"-"`
}

// Time 学年学期配置
type Time struct {
	XueNian string `json:"XueNian"`
	XueQi   string `json:"XueQi"`
}

// WaitCourse 蹲课配置
type WaitCourse struct {
	Interval int    `json:"interval"`
	Enabled  string `json:"enabled"`
}

// SmtpEmail SMTP 邮件配置
type SmtpEmail struct {
	Host     string `json:"host"`
	Username string `json:"username"`
	Password string `json:"-"`
	To       string `json:"to"`
	Enabled  string `json:"enabled"`
}

func (cfg *Config) Validate() error {
	year, err := strconv.Atoi(cfg.Time.XueNian)
	if err != nil || year < 1000 || year > 9999 || (cfg.Time.XueQi != "1" && cfg.Time.XueQi != "2") {
		return errors.New("学年或学期为空")
	}
	if cfg.Course == nil {
		return errors.New("课程为空")
	}
	// 校验课程信息 (2024-2025-1) 是否与学年学期匹配
	for _, k := range cfg.Course.Keys() {
		v, _ := cfg.Course.Get(k)
		if len(k) < 12 {
			return errors.New("课程信息格式错误: " + k)
		}
		if k[1:5] != cfg.Time.XueNian || k[11:12] != cfg.Time.XueQi {
			// k[1:5] 是学年，k[11:12] 是学期
			return errors.New("课程信息学年学期与配置不匹配: " + k)
		}
		if v != "0" && v != "1" {
			return errors.New("课程信息值为空: " + k)
		}
	}
	if (cfg.WaitCourse.Interval <= 0 || cfg.WaitCourse.Interval > int((1<<63-1)/time.Second)) && cfg.WaitCourse.Enabled == "1" {
		return errors.New("WaitCourse为空")
	}
	if cfg.SmtpEmail.Enabled == "1" {
		if cfg.SmtpEmail.Host == "" || cfg.SmtpEmail.Username == "" || cfg.SmtpEmail.To == "" {
			return errors.New("SmtpEmail为空")
		}
	}
	if cfg.StartTime != "" && cfg.WaitCourse.Enabled == "0" {
		if _, err := time.Parse("2006-01-02 15:04:05", cfg.StartTime); err != nil {
			return errors.New("开始时间格式错误")
		}
	}
	if cfg.WaitCourse.Enabled != "0" && cfg.WaitCourse.Enabled != "1" {
		return errors.New("请选择运行模式")
	}
	return nil
}

func Load() (*Config, error) {
	data, err := os.ReadFile("config.json")
	if os.IsNotExist(err) {
		now := time.Now()
		year, term := now.Year(), "1"
		if now.Month() < 9 {
			year--
			if now.Month() >= 2 {
				term = "2"
			}
		}
		return &Config{Time: Time{fmt.Sprint(year), term}, Course: orderedmap.New(), WaitCourse: WaitCourse{60, "0"}, SmtpEmail: SmtpEmail{Enabled: "0"}}, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err = json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	json.Unmarshal(data, &fields)
	if fields["cookies"] != nil || fields["cas_login"] != nil || fields["newjw_login"] != nil || bytes.Contains(data, []byte(`"password"`)) {
		if err = Save(&cfg); err != nil {
			return nil, err
		}
		fmt.Fprintln(os.Stderr, "已迁移旧配置。请检查旧日志并更换曾保存过的凭证。")
	}
	return &cfg, nil
}

func Save(cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(".", ".hdu-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), "config.json")
}
