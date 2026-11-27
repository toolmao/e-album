package service

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net/smtp"
	"strings"
)

// SendEmail 通过 SMTP 发送咨询通知邮件
// smtpHost: SMTP服务器地址, smtpPort: 端口(如465), smtpUser: 发件人邮箱,
// smtpPassword: SMTP密码/授权码, recipients: 收件人列表(换行分隔)
// photoTitle, name, email, phone, message: 咨询信息
func SendEmail(smtpHost, smtpPort, smtpUser, smtpPassword, recipients, photoTitle, name, email, phone, message string) error {
	if smtpHost == "" || smtpUser == "" || smtpPassword == "" || recipients == "" {
		return nil
	}

	// 解析收件人列表（换行分隔，兼容逗号分隔）
	recipientList := parseRecipients(recipients)
	if len(recipientList) == 0 {
		return nil
	}

	// 构建邮件内容
	subject := fmt.Sprintf("=?UTF-8?B?%s?=", base64.StdEncoding.EncodeToString([]byte("【新咨询通知】"+photoTitle)))
	body := buildEmailBody(photoTitle, name, email, phone, message)

	header := fmt.Sprintf("From: %s <%s>\r\n", smtpUser, smtpUser) +
		fmt.Sprintf("To: %s\r\n", strings.Join(recipientList, ",")) +
		fmt.Sprintf("Subject: %s\r\n", subject) +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=UTF-8\r\n" +
		"\r\n"

	msg := []byte(header + body)

	// 组装地址
	addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)

	// 使用 TLS 连接（端口 465 为 SSL/TLS）
	if smtpPort == "465" {
		return sendWithTLS(addr, smtpHost, smtpUser, smtpPassword, recipientList, msg)
	}

	// 使用 STARTTLS（端口 587 或 25）
	auth := smtp.PlainAuth("", smtpUser, smtpPassword, smtpHost)
	return smtp.SendMail(addr, auth, smtpUser, recipientList, msg)
}

// sendWithTLS 通过 SSL/TLS 直接加密连接发送邮件（端口 465）
func sendWithTLS(addr, host, user, password string, recipients []string, msg []byte) error {
	tlsConfig := &tls.Config{
		ServerName: host,
	}

	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("TLS连接失败: %w", err)
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("创建SMTP客户端失败: %w", err)
	}
	defer client.Close()

	auth := smtp.PlainAuth("", user, password, host)
	if err = client.Auth(auth); err != nil {
		return fmt.Errorf("认证失败: %w", err)
	}

	if err = client.Mail(user); err != nil {
		return fmt.Errorf("MAIL FROM失败: %w", err)
	}

	for _, addr := range recipients {
		if err = client.Rcpt(addr); err != nil {
			return fmt.Errorf("RCPT TO(%s)失败: %w", addr, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("DATA失败: %w", err)
	}
	defer w.Close()

	_, err = w.Write(msg)
	if err != nil {
		return fmt.Errorf("写入邮件内容失败: %w", err)
	}

	err = w.Close()
	if err != nil {
		return fmt.Errorf("关闭DATA失败: %w", err)
	}

	return client.Quit()
}

// parseRecipients 解析收件人列表，支持换行和逗号分隔
func parseRecipients(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, ",", "\n")
	parts := strings.Split(s, "\n")
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// buildEmailBody 构建 HTML 格式的邮件正文
func buildEmailBody(photoTitle, name, email, phone, message string) string {
	phoneDisplay := phone
	if phoneDisplay == "" {
		phoneDisplay = "未提供"
	}
	messageDisplay := message
	if messageDisplay == "" {
		messageDisplay = "无"
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head><meta charset="UTF-8"></head>
<body style="margin:0;padding:0;background:#f5f5f5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;">
<table width="100%%" cellpadding="0" cellspacing="0" style="background:#f5f5f5;padding:24px;">
<tr><td align="center">
<table width="480" cellpadding="0" cellspacing="0" style="background:#fff;border-radius:12px;overflow:hidden;box-shadow:0 2px 8px rgba(0,0,0,0.08);">
  <tr><td style="background:#1a1a1a;padding:24px 28px;">
    <h2 style="margin:0;color:#fff;font-size:18px;">&#128247; 新咨询通知</h2>
    <p style="margin:6px 0 0;color:rgba(255,255,255,0.6);font-size:13px;">有新的访客咨询，详情如下</p>
  </td></tr>
  <tr><td style="padding:24px 28px;">
    <table width="100%%" cellpadding="0" cellspacing="0">
      <tr><td style="padding:10px 0;border-bottom:1px solid #eee;">
        <span style="color:#999;font-size:13px;">咨询图片</span><br>
        <span style="color:#333;font-size:15px;font-weight:600;">%s</span>
      </td></tr>
      <tr><td style="padding:10px 0;border-bottom:1px solid #eee;">
        <span style="color:#999;font-size:13px;">姓名</span><br>
        <span style="color:#333;font-size:15px;">%s</span>
      </td></tr>
      <tr><td style="padding:10px 0;border-bottom:1px solid #eee;">
        <span style="color:#999;font-size:13px;">邮箱</span><br>
        <span style="color:#333;font-size:15px;">%s</span>
      </td></tr>
      <tr><td style="padding:10px 0;border-bottom:1px solid #eee;">
        <span style="color:#999;font-size:13px;">电话</span><br>
        <span style="color:#333;font-size:15px;">%s</span>
      </td></tr>
      <tr><td style="padding:10px 0;">
        <span style="color:#999;font-size:13px;">留言</span><br>
        <span style="color:#333;font-size:15px;">%s</span>
      </td></tr>
    </table>
  </td></tr>
  <tr><td style="padding:16px 28px;background:#fafafa;text-align:center;">
    <span style="color:#999;font-size:12px;">此邮件由 E-album 系统自动发送</span>
  </td></tr>
</table>
</td></tr>
</table>
</body>
</html>`, photoTitle, name, email, phoneDisplay, messageDisplay)
}
