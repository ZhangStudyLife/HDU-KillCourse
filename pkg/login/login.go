package login

import (
	"errors"
	"strings"

	"github.com/cr4n5/HDU-KillCourse/client"
	"github.com/cr4n5/HDU-KillCourse/config"
	"github.com/cr4n5/HDU-KillCourse/log"
	"github.com/cr4n5/HDU-KillCourse/util"
)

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
		return errors.New("用户名或密码不正确！")
	}

	return nil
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
	result, err := c.CasLoginPost(casLoginReq)
	if err != nil {
		return err
	}
	// 判断是否登录成功
	if strings.Contains(result, "统一身份认证") {
		return errors.New("用户名或密码不正确！")
	}

	// 通过cas登录newjw
	log.Info("正在通过cas登录newjw...")
	result, err = c.CasLoginNewjw()
	if err != nil {
		return err
	}
	// 判断是否登录成功
	if !strings.Contains(result, "杭州电子科技大学本科教学管理服务平台") {
		return errors.New("未知错误, cas登录newjw失败, 请重新尝试登录")
	}

	return nil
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
		return err
	}
	if qrLoginStatus.Code != 200 {
		return errors.New("二维码已过期，请重新扫码")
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
	result, err := c.CasLoginPost(casLoginReq)
	if err != nil {
		return err
	}
	// 判断是否登录成功
	if strings.Contains(result, "用户名密码登录") {
		return errors.New("cas使用钉钉扫码登录失败！")
	}

	// 通过cas登录newjw
	log.Info("正在通过cas登录newjw...")
	result, err = c.CasLoginNewjw()
	if err != nil {
		return err
	}
	// 判断是否登录成功
	if !strings.Contains(result, "杭州电子科技大学本科教学管理服务平台") {
		return errors.New("未知错误, cas登录newjw失败, 请重新尝试登录")
	}

	return nil
}
