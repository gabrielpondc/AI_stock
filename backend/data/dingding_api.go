package data

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/go-resty/resty/v2"
	"go-stock/backend/logger"
)

// @Author spark
// @Date 2025/1/3 13:53
// @Desc
//-----------------------------------------------------------------------------------

type DingDingAPI struct {
	client *resty.Client
}

func NewDingDingAPI() *DingDingAPI {
	return &DingDingAPI{
		client: resty.New(),
	}
}

func (DingDingAPI) SendDingDingMessage(message string) string {
	if GetSettingConfig().DingPushEnable == false {
		//logger.SugaredLogger.Info("钉钉推送未开启")
		return "钉钉推送未开启"
	}
	// 发送钉钉消息
	resp, err := resty.New().R().
		SetHeader("Content-Type", "application/json").
		SetBody(message).
		Post(getApiURL())
	if err != nil {
		logger.SugaredLogger.Error(err.Error())
		return "发送钉钉消息失败"
	}
	logger.SugaredLogger.Infof("send dingding message: %s", resp.String())
	return "发送钉钉消息成功"
}

func getApiURL() string {
	config := GetSettingConfig()
	if config.DingRobot == "" {
		return ""
	}
	if !config.DingRobotSignature || config.DingRobotSecret == "" {
		return config.DingRobot
	}
	parsed, err := url.Parse(config.DingRobot)
	if err != nil {
		return config.DingRobot
	}
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	query := parsed.Query()
	query.Set("timestamp", timestamp)
	query.Set("sign", computeDingSignature(timestamp, config.DingRobotSecret))
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func computeDingSignature(timestamp string, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "\n" + secret))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func (DingDingAPI) SendToDingDing(title, message string) string {
	// 发送钉钉消息
	resp, err := resty.New().R().
		SetHeader("Content-Type", "application/json").
		SetBody(&Message{
			Msgtype: "markdown",
			Markdown: Markdown{
				Title: "go-stock " + title,
				Text:  message,
			},
			At: At{
				IsAtAll: true,
			},
		}).
		Post(getApiURL())
	if err != nil {
		logger.SugaredLogger.Error(err.Error())
		return "发送钉钉消息失败"
	}
	logger.SugaredLogger.Infof("send dingding message: %s", resp.String())
	return "发送钉钉消息成功"
}

type Message struct {
	Msgtype  string   `json:"msgtype"`
	Markdown Markdown `json:"markdown"`
	At       At       `json:"at"`
}

type Markdown struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

type At struct {
	AtMobiles []string `json:"atMobiles"`
	AtUserIds []string `json:"atUserIds"`
	IsAtAll   bool     `json:"isAtAll"`
}

type Image struct {
	Base64 string `json:"base64"`
	Md5    string `json:"md5"`
}

type ImageMessage struct {
	Msgtype string `json:"msgtype"`
	Image   Image  `json:"image"`
}

func (DingDingAPI) SendImage(base64Data string) string {
	if GetSettingConfig().DingPushEnable == false {
		return "钉钉推送未开启"
	}
	if base64Data == "" {
		return "图片内容为空"
	}
	decoded, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		logger.SugaredLogger.Error("decode base64 failed:", err)
		return "图片数据异常"
	}

	hash := fmt.Sprintf("%x", md5.Sum(decoded))
	resp, err := resty.New().R().
		SetHeader("Content-Type", "application/json").
		SetBody(ImageMessage{
			Msgtype: "image",
			Image: Image{
				Base64: base64Data,
				Md5:    hash,
			},
		}).
		Post(getApiURL())
	if err != nil {
		logger.SugaredLogger.Error(err.Error())
		return "发送钉钉消息失败"
	}
	logger.SugaredLogger.Infof("send dingding image: %s", resp.String())
	return "发送钉钉消息成功"
}
