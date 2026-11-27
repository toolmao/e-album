# E-album

一个极简的电子相册服务：单个二进制文件 + SQLite，内置管理后台、多语言、二维码分享与访客咨询通知。

适合摄影师、工作室或个人用来快速搭建自己的作品展示页。

## 功能特性

- **图集管理**：批量上传，同标题的图片自动归为一组，支持追加、编辑、删除
- **滑动浏览**：移动端上下滑动切换图集、左右滑动切换组内图片；PC 端支持鼠标拖拽与滚轮
- **图片缩放**：双击/双指缩放，拖拽平移
- **多语言**：界面文案内置中英文，相册内容（标题、分类、描述、关于）可按语种分别填写
- **二维码分享**：一键生成并下载相册二维码
- **咨询通知**：访客留下联系方式后，可同时推送到企业微信、钉钉、飞书群机器人或 SMTP 邮箱
- **咨询记录**：后台查看所有访客留言，按时间倒序
- **单文件部署**：模板与静态资源通过 `go:embed` 嵌入二进制，运行时不依赖 Node、Nginx 或外部数据库

## 技术栈

| 层 | 选型 |
|----|------|
| 后端 | Go 1.25、Gin |
| ORM | GORM |
| 数据库 | SQLite（[glebarez/sqlite](https://github.com/glebarez/sqlite)，纯 Go 实现，无需 CGO） |
| 前端 | 服务端模板 + htmx + 原生 JavaScript/CSS |
| 鉴权 | Cookie Session（HttpOnly + SameSite=Lax） |

## 截图

<p align="center">
  <img src="docs/screenshot-home.jpg" height="420" alt="移动端相册" />
  &nbsp;&nbsp;
  <img src="docs/screenshot-admin.png" height="420" alt="管理后台" />
</p>

左：手机端相册页，全屏滑动浏览 · 右：后台上传与图集管理

## 快速开始

### 从源码运行

```bash
git clone https://github.com/toolmao/e-album.git
cd e-album
go mod download
go run .
```

打开 <http://localhost:8080>。

### 使用编译好的二进制

```bash
go build -o e-album .
./e-album
```

交叉编译 Linux（推荐静态编译，方便上传到服务器）：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o e-album-linux .
```

首次启动会自动完成：

1. 创建 SQLite 数据库 `data/e-album.db`
2. 创建上传目录 `static/uploads/`
3. 创建账号 `admin`，初始密码 `admin123`（可用 `ADMIN_PASSWORD` 覆盖）

> 登录后请立即在「设置」中修改密码。

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | HTTP 监听端口 |
| `DB_PATH` | `data/e-album.db` | SQLite 数据库文件路径，目录会自动创建 |
| `SESSION_SECRET` | 随机生成 | Cookie 签名密钥。**生产环境务必固定该值**，否则重启后需重新登录 |
| `ADMIN_PASSWORD` | `admin123` | 仅首次初始化数据库时生效，用于设置管理员密码 |

示例：

```bash
SESSION_SECRET="$(openssl rand -hex 32)" \
ADMIN_PASSWORD="换成你的密码" \
PORT=8080 \
./e-album
```

## 使用说明

### 上传与图集

进入 `/admin`，上传时填写「标题」即可。相同标题的多张图片会自动成为一个图集，在相册页可左右滑动切换。图集卡片支持追加图片、编辑元数据、整组删除。

### 多语言

在「设置 → 语言」中勾选需要启用的语种。启用后，上传与编辑表单会为每个非默认语种显示对应的标题/分类/描述输入框；相册页面右上角会出现语言切换入口。

### 咨询通知

在「设置」中按需填写，可同时启用多个渠道：

- **企业微信群机器人**：`https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=...`
- **钉钉群机器人**：`https://oapi.dingtalk.com/robot/send?access_token=...`（安全设置建议选「自定义关键词」并加入「咨询」）
- **飞书群机器人**：`https://open.feishu.cn/open-apis/bot/v2/hook/...`
- **邮箱通知**：填写 SMTP 服务器、端口（推荐 465）、发件人邮箱、SMTP 授权码与收件人列表

通知为异步发送，失败会记录在服务日志中。

## 部署

### 目录结构

```
/opt/e-album/
├── e-album               # 二进制
├── data/                 # SQLite 数据库（自动创建，需持久化）
└── static/uploads/       # 上传的图片（自动创建，需持久化）
```

### systemd

```ini
# /etc/systemd/system/e-album.service
[Unit]
Description=E-album
After=network.target

[Service]
Type=simple
WorkingDirectory=/opt/e-album
ExecStart=/opt/e-album/e-album
Environment=PORT=8080
Environment=SESSION_SECRET=请替换为固定的随机字符串
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now e-album
```

### Nginx 反向代理

```nginx
server {
    listen 80;
    server_name album.example.com;

    client_max_body_size 200m;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

> 使用 HTTPS 时，`X-Forwarded-Proto` 会被用于生成二维码中的相册地址。

### Docker

```bash
docker build -t e-album .
docker run -d --name e-album -p 8080:8080 \
  -e SESSION_SECRET="$(openssl rand -hex 32)" \
  -v ealbum-data:/app/data \
  -v ealbum-uploads:/app/static/uploads \
  e-album
```

## 项目结构

```
.
├── main.go              # 入口：配置、数据库、模板、静态资源
├── config/              # 环境变量与 DSN
├── model/               # User / Photo / Consultation、多语言元数据
├── handler/             # 相册、上传、设置、登录
├── middleware/          # Session 鉴权
├── router/              # 路由注册
├── service/             # 群机器人推送、SMTP 邮件、二维码
├── templates/           # 服务端模板
└── static/              # CSS/JS（编译期嵌入）与 uploads（运行时）
```

## 安全说明

- 管理后台需要登录，Session Cookie 使用 `HttpOnly` + `SameSite=Lax`
- 上传限制：单张图片 20MB，单次请求 200MB，仅接受 jpg/jpeg/png/gif/webp
- 图片会统一压缩至最长边 2560px 并转码为 JPEG
- 生产环境请务必设置固定的 `SESSION_SECRET`，并修改默认密码

## 许可证

[MIT](LICENSE)