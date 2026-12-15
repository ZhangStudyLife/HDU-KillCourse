package login

import (
	"strings"

	"github.com/cr4n5/HDU-KillCourse/client"
	"github.com/cr4n5/HDU-KillCourse/config"
	"github.com/cr4n5/HDU-KillCourse/log"
	"github.com/cr4n5/HDU-KillCourse/util"
)

// 仅允许固定的提示文本进入界面和日志，避免输出带票据的请求地址。
type Message string

func (m Message) Error() string { return string(m) }

func verify(c *client.Client) error {
	log.Info("正在验证教务登录状态")
	if err := c.GetStuInfo(); err != nil {
		return Message("教务系统未确认登录，请在学校官网检查是否需要额外验证")
	}
	return nil
}

func finishCAS(c *client.Client, req *client.CasLoginReq) error {
	if _, err := c.CasLoginPost(req); err != nil {
		return Message("统一身份认证提交失败，请重新登录")
	}
	log.Info("正在进入教务系统")
	if err := c.CasLoginNewjw(); err != nil {
		return Message("统一身份认证返回后，跳转教务系统失败")
	}
	return verify(c)
}

// NewjwLogin newjw登录
func NewjwLogin(c *client.Client, cfg *config.Config) error {
	log.Info("获取csrftoken...")
	// 获取csrftoken
	csrftoken, err := c.GetCsrftoken()
	if err != nil {
		return err
	}

	log.Info("获取公钥...")
	// 获取公钥
	publicKey, err := c.GetPublicKey()
	if err != nil {
		return err
	}

	// 加密密码
	encryptedPassword, err := util.RsaEncrypt(publicKey.Modules, cfg.NewjwLogin.Password)
	if err != nil {
		return err
	}

	log.Info("正在登录...")
	// 登录
	loginReq := &client.LoginReq{
		Csrftoken: csrftoken,
		Username:  cfg.NewjwLogin.Username,
		Password:  encryptedPassword,
	}
	result, err := c.NewjwLoginPost(loginReq)
	if err != nil {
		return err
	}

	// 判断是否登录成功
	if strings.Contains(result, "用户名或密码不正确，请重新输入") {
		return Message("教务用户名或密码不正确")
	}

	return verify(c)
}

// CasPassWordLogin cas使用用户名密码登录
func CasPassWordLogin(c *client.Client, cfg *config.Config) error {
	log.Info("获取cas登录配置...")
	// 获取cas登录配置
	execution, croypto, err := c.GetCasLoginConfig()
	if err != nil {
		return err
	}

	// 加密密码
	encryptedPassword, err := util.AesEncrypt(croypto, cfg.CasLogin.Password)
	if err != nil {
		return err
	}

	log.Info("正在cas登录...")
	// cas登录
	casLoginReq := &client.CasLoginReq{
		Username:    cfg.CasLogin.Username,
		Type:        "UsernamePassword",
		EventID:     "submit",
		Geolocation: "",
		Execution:   execution,
		CaptchaCode: "",
		Croypto:     croypto,
		Password:    encryptedPassword,
	}
	return finishCAS(c, casLoginReq)
}

// CasQrLogin cas使用钉钉扫码登录
func CasQrLogin(c *client.Client, show func([]byte)) error {
	log.Info("获取cas登录配置...")
	// 获取cas登录配置
	execution, _, err := c.GetCasLoginConfig()
	if err != nil {
		return err
	}

	log.Info("正在获取QrLoginId...")
	// 获取QrLoginId
	qrLoginIdResp, err := c.GetQrLoginId()
	if err != nil {
		return err
	}

	log.Info("正在获取二维码...")
	log.Info("请使用钉钉扫码登录")
	qrCodeBytes, err := c.GetQrCode(qrLoginIdResp.Data)
	if err != nil {
		return err
	}
	show(qrCodeBytes)
	qrLoginStatus, err := c.GetQrLoginStatus(qrLoginIdResp.Data)
	show(nil)
	if err != nil {
		return Message("等待钉钉确认超时或连接中断，请重新扫码")
	}
	if qrLoginStatus.Code != 200 || qrLoginStatus.Data == "" {
		return Message("钉钉未返回有效确认，请重新扫码")
	}
	log.Info("正在cas登录...")
	// cas登录
	casLoginReq := &client.CasLoginReq{
		Username:    qrLoginStatus.Data,
		Type:        "dingDingQr",
		EventID:     "submit",
		Geolocation: "",
		Execution:   execution,
	}
	return finishCAS(c, casLoginReq)
}
