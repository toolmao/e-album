package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ============================
// 企业微信
// ============================

type wechatMessage struct {
	MsgType  string         `json:"msgtype"`
	Markdown wechatMarkdown `json:"markdown"`
}

type wechatMarkdown struct {
	Content string `json:"content"`
}

func SendWechat(webhookURL, photoTitle, name, email, phone, message string) error {
	if webhookURL == "" {
		return nil
	}
	content := buildMarkdown(photoTitle, name, email, phone, message)
	msg := wechatMessage{MsgType: "markdown", Markdown: wechatMarkdown{Content: content}}
	return postJSON(webhookURL, msg, "企业微信")
}

// ============================
// 钉钉
// ============================

type dingtalkMessage struct {
	MsgType  string           `json:"msgtype"`
	Markdown dingtalkMarkdown `json:"markdown"`
}

type dingtalkMarkdown struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

func SendDingtalk(webhookURL, photoTitle, name, email, phone, message string) error {
	if webhookURL == "" {
		return nil
	}
	text := buildMarkdown(photoTitle, name, email, phone, message)
	msg := dingtalkMessage{
		MsgType:  "markdown",
		Markdown: dingtalkMarkdown{Title: "新咨询通知", Text: text},
	}
	return postJSON(webhookURL, msg, "钉钉")
}

// ============================
// 飞书
// ============================

type feishuMessage struct {
	MsgType string        `json:"msg_type"`
	Content feishuContent `json:"content"`
}

type feishuContent struct {
	Post feishuPost `json:"post"`
}

type feishuPost struct {
	ZhCN feishuPostBody `json:"zh_cn"`
}

type feishuPostBody struct {
	Title   string             `json:"title"`
	Content [][]feishuPostItem `json:"content"`
}

type feishuPostItem struct {
	Tag  string `json:"tag"`
	Text string `json:"text"`
}

func SendFeishu(webhookURL, photoTitle, name, email, phone, message string) error {
	if webhookURL == "" {
		return nil
	}
	phoneDisplay := phone
	if phoneDisplay == "" {
		phoneDisplay = "未提供"
	}
	messageDisplay := message
	if messageDisplay == "" {
		messageDisplay = "无"
	}

	msg := feishuMessage{
		MsgType: "post",
		Content: feishuContent{
			Post: feishuPost{
				ZhCN: feishuPostBody{
					Title: "新咨询通知",
					Content: [][]feishuPostItem{
						{{Tag: "text", Text: fmt.Sprintf("图片: %s", photoTitle)}},
						{{Tag: "text", Text: fmt.Sprintf("姓名: %s", name)}},
						{{Tag: "text", Text: fmt.Sprintf("邮箱: %s", email)}},
						{{Tag: "text", Text: fmt.Sprintf("电话: %s", phoneDisplay)}},
						{{Tag: "text", Text: fmt.Sprintf("留言: %s", messageDisplay)}},
						{{Tag: "text", Text: fmt.Sprintf("时间: %s", time.Now().Format("2006-01-02 15:04:05"))}},
					},
				},
			},
		},
	}
	return postJSON(webhookURL, msg, "飞书")
}

// ============================
// 公共工具
// ============================

func buildMarkdown(photoTitle, name, email, phone, message string) string {
	phoneDisplay := phone
	if phoneDisplay == "" {
		phoneDisplay = "未提供"
	}
	messageDisplay := message
	if messageDisplay == "" {
		messageDisplay = "无"
	}
	return fmt.Sprintf(
		"## 📷 新咨询通知\n"+
			"> **图片**: %s\n"+
			"> **姓名**: %s\n"+
			"> **邮箱**: %s\n"+
			"> **电话**: %s\n"+
			"> **留言**: %s\n"+
			"> **时间**: %s",
		photoTitle, name, email, phoneDisplay, messageDisplay,
		time.Now().Format("2006-01-02 15:04:05"),
	)
}

func postJSON(url string, payload interface{}, platform string) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s推送失败, 状态码: %d, 响应: %s", platform, resp.StatusCode, string(respBody))
	}

	// 企业微信/钉钉用 errcode，飞书用 code
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		Code    int    `json:"code"`
		Msg     string `json:"msg"`
	}
	if err := json.Unmarshal(respBody, &result); err == nil {
		if result.ErrCode != 0 {
			return fmt.Errorf("%s推送失败: errcode=%d %s", platform, result.ErrCode, result.ErrMsg)
		}
		if result.Code != 0 {
			return fmt.Errorf("%s推送失败: code=%d %s", platform, result.Code, result.Msg)
		}
	}
	return nil
}
