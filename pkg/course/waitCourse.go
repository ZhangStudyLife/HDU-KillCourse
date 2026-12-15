package course

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/cr4n5/HDU-KillCourse/client"
	"github.com/cr4n5/HDU-KillCourse/config"
	"github.com/cr4n5/HDU-KillCourse/log"
	"github.com/cr4n5/HDU-KillCourse/util"
)

// StartWaitCourse 开始蹲课
func StartWaitCourse(ctx context.Context, c *client.Client, cfg *config.Config, courses *client.GetCourseResp, CourseName string) error {
	firstRun := true

	for {
		if firstRun {
			firstRun = false
		} else {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(cfg.WaitCourse.Interval) * time.Second):
			}
		}

		// 检验是否有余量
		isOk, err := GetIsCourseOk(c, cfg, courses, CourseName)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			log.Error(CourseName + "查询失败")
			if err.Error() == "可能登录过期" {
				return err
			}
			SendEmail(cfg, "查询失败", CourseName+"查询失败,将会继续蹲课: ")
			continue
		}

		if isOk {
			// 选课
			err := HandleCourse(c, cfg, courses, CourseName, "1")
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				SendEmail(cfg, "提交未确认", CourseName+" 请人工核对")
				return err
			}
			log.Info("选课成功 " + CourseName)
			SendEmail(cfg, "选课成功", CourseName)
			return nil
		}
	}
}

// SendEmail 发送邮件
func SendEmail(cfg *config.Config, subject string, body string) {
	if cfg.SmtpEmail.Enabled == "1" {
		err := util.SendEmail(cfg.SmtpEmail.Host, cfg.SmtpEmail.Username, cfg.SmtpEmail.Password, cfg.SmtpEmail.To, subject, body)
		if err != nil {
			log.Error("发送邮件失败")
		}
	}
}

// GetIsCourseOk 检验是否有余量
func GetIsCourseOk(c *client.Client, cfg *config.Config, course *client.GetCourseResp, CourseName string) (bool, error) {
	for _, v := range course.Items {
		if v.Jxbmc == CourseName {
			// 更改Kklxdm
			Kklxdm := v.Kklxmc
			if Kklxdm == "主修课程" {
				Kklxdm = "01"
			} else if Kklxdm == "通识选修课" {
				Kklxdm = "10"
			} else if Kklxdm == "体育分项" {
				Kklxdm = "05"
			} else if Kklxdm == "特殊课程" {
				Kklxdm = "09"
			} else {
				return false, errors.New("课程类型错误")
			}

			// 设置Xqm
			Xqm := cfg.Time.XueQi
			if Xqm == "1" {
				Xqm = "3"
			} else if Xqm == "2" {
				Xqm = "12"
			} else {
				return false, errors.New("学期格式错误")
			}

			// 获取课程是否有余量
			req := &client.SearchCourseReq{
				Xkxnm:      cfg.Time.XueNian,
				Xkxqm:      Xqm,
				Kklxdm:     Kklxdm,
				Kspage:     "1",
				Jspage:     "10",
				Yllist:     "1",
				Filterlist: CourseName,
				NjdmIDXs:   c.NjdmIDXs,
				ZyhIDXs:    c.ZyhIDXs,
			}

			// 发送请求
			result, err := c.SearchCourse(req)
			if err != nil {
				return false, err
			}

			// 检验是否有余量, TmpList是否长度为0
			if len(result.TmpList) == 0 {
				log.Info(CourseName + "" + v.Kcmc + ": " + "课程无余量")
				return false, nil
			} else {
				log.Info(CourseName + "" + v.Kcmc + ": " + "课程有余量")
				return true, nil
			}

		}
	}
	return false, errors.New(CourseName + "课程不存在")
}

func WaitCourse(ctx context.Context, c *client.Client, cfg *config.Config, courses *client.GetCourseResp) error {
	if err := Prepare(c, cfg); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	c = c.WithContext(ctx)
	defer cancel()
	var wg sync.WaitGroup
	results := make(chan error, len(cfg.Course.Keys()))
	for _, name := range cfg.Course.Keys() {
		if flag, _ := cfg.Course.Get(name); flag != "1" {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := StartWaitCourse(ctx, c, cfg, courses, name)
			if err != nil && err.Error() == "可能登录过期" {
				cancel()
			}
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	var result error
	for err := range results {
		if err != nil && (result == nil || err.Error() == "可能登录过期") {
			result = err
		}
	}
	return result
}
