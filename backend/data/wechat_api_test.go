package data

import (
	"testing"
)

// TestVerifySignature 测试微信签名验证
func TestVerifySignature(t *testing.T) {
	wechat := NewWeChatAPI()

	// 测试用例：使用微信官方文档中的示例
	// 假设token为"test_token"
	timestamp := "1234567890"
	nonce := "test_nonce"

	// 这里需要根据实际的token计算正确的signature
	// signature = sha1(sort(token, timestamp, nonce))
	// 正确的signature应该是: 计算token="test_token", timestamp="1234567890", nonce="test_nonce"的sha1值

	// 测试正确的签名
	// validSignature := "f21891de399b4e9f9f7f1b0e5c4d8c5e8f7a6b9c" // 这是一个示例值

	// 注意：这个测试需要在配置了正确的WeChatToken后才能运行
	// result := wechat.VerifySignature(validSignature, timestamp, nonce)
	// if !result {
	// 	t.Errorf("Expected signature verification to pass, but it failed")
	// }

	// 测试错误的签名
	invalidSignature := "invalid_signature"
	result := wechat.VerifySignature(invalidSignature, timestamp, nonce)
	if result {
		t.Errorf("Expected signature verification to fail, but it passed")
	}
}

// TestGetAccessToken 测试获取access_token
func TestGetAccessToken(t *testing.T) {
	// wechat := NewWeChatAPI()

	// 注意：这个测试需要配置真实的AppID和AppSecret才能运行
	// 在实际测试环境中，应该使用mock或测试服务器

	// token, err := wechat.GetAccessToken()
	// if err != nil {
	// 	t.Errorf("Failed to get access token: %v", err)
	// }
	// if token == "" {
	// 	t.Errorf("Access token is empty")
	// }

	t.Log("TestGetAccessToken: Skipped - requires valid WeChat credentials")
}

// TestSendWeChatMessage 测试发送微信消息
func TestSendWeChatMessage(t *testing.T) {
	// wechat := NewWeChatAPI()

	// 注意：这个测试需要配置真实的微信凭证才能运行
	// 在实际测试环境中，应该使用mock或测试服务器

	// result := wechat.SendWeChatMessage("测试标题", "测试内容")
	// if result != "微信消息发送成功" {
	// 	t.Errorf("Failed to send WeChat message: %s", result)
	// }

	t.Log("TestSendWeChatMessage: Skipped - requires valid WeChat credentials and user OpenID")
}
