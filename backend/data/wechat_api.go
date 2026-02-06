package data

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go-stock/backend/logger"
	"sort"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

// @Author Gabriel
// @Date 2025/12/31
// @Desc WeChat Push Notification API
// -----------------------------------------------------------------------------------

type WeChatAPI struct {
	client      *resty.Client
	accessToken string
	tokenExpiry time.Time
}

func NewWeChatAPI() *WeChatAPI {
	return &WeChatAPI{
		client: resty.New(),
	}
}

// VerifySignature 验证微信服务器签名
// 参考: https://developers.weixin.qq.com/doc/subscription/guide/dev/push/
func (w *WeChatAPI) VerifySignature(signature, timestamp, nonce string) bool {
	config := GetSettingConfig()
	if !config.WeChatPushEnable {
		logger.SugaredLogger.Error("微信推送未开启")
		return false
	}

	token := config.WeChatToken
	if token == "" {
		logger.SugaredLogger.Error("微信Token未配置")
		return false
	}

	// 1. 将token、timestamp、nonce三个参数进行字典序排序
	params := []string{token, timestamp, nonce}
	sort.Strings(params)

	// 2. 将三个参数字符串拼接成一个字符串进行sha1加密
	str := strings.Join(params, "")
	h := sha1.New()
	h.Write([]byte(str))
	encrypted := hex.EncodeToString(h.Sum(nil))

	// 3. 开发者获得加密后的字符串可与signature对比，标识该请求来源于微信
	return encrypted == signature
}

// GetAccessToken 获取access_token
func (w *WeChatAPI) GetAccessToken() (string, error) {
	// 如果token未过期，直接返回
	if w.accessToken != "" && time.Now().Before(w.tokenExpiry) {
		return w.accessToken, nil
	}

	config := GetSettingConfig()
	if config.WeChatAppID == "" || config.WeChatAppSecret == "" {
		return "", fmt.Errorf("微信AppID或AppSecret未配置")
	}

	url := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=%s&secret=%s",
		config.WeChatAppID, config.WeChatAppSecret)

	resp, err := w.client.R().Get(url)
	if err != nil {
		logger.SugaredLogger.Errorf("获取微信access_token失败: %v", err)
		return "", err
	}

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}

	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		logger.SugaredLogger.Errorf("解析access_token响应失败: %v", err)
		return "", err
	}

	if result.ErrCode != 0 {
		logger.SugaredLogger.Errorf("获取access_token失败: %s", result.ErrMsg)
		return "", fmt.Errorf("获取access_token失败: %s", result.ErrMsg)
	}

	// 缓存token，提前5分钟过期
	w.accessToken = result.AccessToken
	w.tokenExpiry = time.Now().Add(time.Duration(result.ExpiresIn-300) * time.Second)

	return w.accessToken, nil
}

// SendWeChatMessage 发送微信模板消息
func (w *WeChatAPI) SendWeChatMessage(title, content string) string {
	config := GetSettingConfig()
	if !config.WeChatPushEnable {
		return "微信推送未开启"
	}

	accessToken, err := w.GetAccessToken()
	if err != nil {
		logger.SugaredLogger.Errorf("获取access_token失败: %v", err)
		return "获取access_token失败: " + err.Error()
	}

	// 构建消息体
	// 注意：这里使用客服消息接口，实际使用时可能需要根据具体需求调整为模板消息或订阅消息
	message := map[string]interface{}{
		"touser":  "OPENID", // 需要替换为实际的用户OpenID
		"msgtype": "text",
		"text": map[string]string{
			"content": fmt.Sprintf("%s\n%s", title, content),
		},
	}

	url := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/message/custom/send?access_token=%s", accessToken)

	resp, err := w.client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(message).
		Post(url)

	if err != nil {
		logger.SugaredLogger.Errorf("发送微信消息失败: %v", err)
		return "发送微信消息失败: " + err.Error()
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}

	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		logger.SugaredLogger.Errorf("解析微信消息响应失败: %v", err)
		return "解析微信消息响应失败: " + err.Error()
	}

	if result.ErrCode != 0 {
		logger.SugaredLogger.Errorf("发送微信消息失败: %s", result.ErrMsg)
		return fmt.Sprintf("发送微信消息失败: %s", result.ErrMsg)
	}

	logger.SugaredLogger.Infof("微信消息发送成功")
	return "微信消息发送成功"
}

// SendTemplateMessage 发送微信模板消息
func (w *WeChatAPI) SendTemplateMessage(openID, templateID string, data map[string]interface{}) string {
	config := GetSettingConfig()
	if !config.WeChatPushEnable {
		return "微信推送未开启"
	}

	accessToken, err := w.GetAccessToken()
	if err != nil {
		logger.SugaredLogger.Errorf("获取access_token失败: %v", err)
		return "获取access_token失败: " + err.Error()
	}

	// 构建模板消息
	message := map[string]interface{}{
		"touser":      openID,
		"template_id": templateID,
		"data":        data,
	}

	url := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/message/template/send?access_token=%s", accessToken)

	resp, err := w.client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(message).
		Post(url)

	if err != nil {
		logger.SugaredLogger.Errorf("发送微信模板消息失败: %v", err)
		return "发送微信模板消息失败: " + err.Error()
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		MsgID   int64  `json:"msgid"`
	}

	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		logger.SugaredLogger.Errorf("解析微信模板消息响应失败: %v", err)
		return "解析微信模板消息响应失败: " + err.Error()
	}

	if result.ErrCode != 0 {
		logger.SugaredLogger.Errorf("发送微信模板消息失败: %s", result.ErrMsg)
		return fmt.Sprintf("发送微信模板消息失败: %s", result.ErrMsg)
	}

	logger.SugaredLogger.Infof("微信模板消息发送成功, msgid: %d", result.MsgID)
	return "微信模板消息发送成功"
}
