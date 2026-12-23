# E-album

**A TikTok-style full-screen photo album** — one Go binary plus SQLite. Print the QR code on your business card, and whoever scans it lands straight in your gallery. When a visitor taps "Inquire", the message goes directly to your WeCom, DingTalk or Feishu group chat.

[English](README.md) · [中文](README.zh.md)

Built for photographers, designers, studios — anyone who wants a portfolio behind a single link.

## Highlights

### TikTok-style full-screen browsing

Swipe up and down to move between album groups, left and right to move through the photos inside one group, looping at both ends. No thumbnail grid, no pagination buttons — just an immersive, full-screen photo the moment the page opens, like scrolling a short-video feed.

### Pinch to zoom in on details

Pinch with two fingers to zoom, double-tap to reset, drag to pan. On desktop, use the scroll wheel, double-click, or mouse drag. Zoom range is 1x–5x, and zooming never triggers accidental page swipes.

### QR code for your business card

Generate the album QR code in the admin panel and download it as a PNG. Print it on a business card, poster or booth stand — a scan opens the album, no URL to type. Deployed over HTTPS, the code automatically points to the https address.

### Inquiry button that reaches your IM

The "Inquire" button opens a short form. After the visitor submits a name, email (required) and message, the inquiry is pushed asynchronously to your configured WeCom / DingTalk / Feishu group bot or mailbox, and archived in the admin panel's consultation list.

## Screenshots

<p align="center">
  <img src="docs/screenshot-home.jpg" height="420" alt="Mobile album view" />
  &nbsp;&nbsp;
  <img src="docs/screenshot-admin.png" height="420" alt="Admin panel" />
</p>

Left: the album on a phone, full-screen swipe browsing · Right: upload and album management

## Features

| Feature | Description |
|---------|-------------|
| Album groups | Batch upload; photos sharing a title form one group; append, edit or delete a whole group |
| Swipe browsing | Swipe vertically between groups and horizontally within a group; mouse drag and wheel on desktop |
| Gesture zoom | Pinch / double-tap / wheel zoom, 1x–5x, drag to pan |
| QR sharing | Generate and download a QR code, ready for print |
| Inquiry notifications | WeCom / DingTalk / Feishu group bots + SMTP email, several channels at once |
| Consultation log | Every visitor message in the admin panel, newest first |
| Multi-language | Built-in Chinese and English UI; content can be translated per language |
| Single-binary deploy | Templates and static assets embedded via `go:embed`; no Node, Nginx or external database needed |

## Tech stack

| Layer | Choice |
|-------|--------|
| Backend | Go 1.25, Gin |
| ORM | GORM |
| Database | SQLite ([glebarez/sqlite](https://github.com/glebarez/sqlite), pure Go, no CGO) |
| Frontend | Server-side templates + htmx + vanilla JavaScript/CSS |
| Auth | Cookie session (HttpOnly + SameSite=Lax) |

## Getting started

### Run from source

```bash
git clone https://github.com/toolmao/e-album.git
cd e-album
go mod download
go run .
```

Open <http://localhost:8080>.

### Run a prebuilt binary

Download the build for your platform from [Releases](https://github.com/toolmao/e-album/releases), or compile locally:

```bash
go build -o e-album .
./e-album
```

Cross-compile for Linux (static build, easy to ship to a server):

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o e-album-linux .
```

On first start the app automatically:

1. Creates the SQLite database at `data/e-album.db`
2. Creates the upload directory `static/uploads/`
3. Creates the account `admin` with password `admin123` (override with `ADMIN_PASSWORD`)

> Change the password in Settings right after your first login.

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP listen port |
| `DB_PATH` | `data/e-album.db` | SQLite file path; the parent directory is created automatically |
| `SESSION_SECRET` | random | Cookie signing key. **Set a fixed value in production**, otherwise every restart logs everyone out |
| `ADMIN_PASSWORD` | `admin123` | Used only when the database is first initialized |

Example:

```bash
SESSION_SECRET="$(openssl rand -hex 32)" \
ADMIN_PASSWORD="your-password" \
PORT=8080 \
./e-album
```

## Usage

### Uploading and album groups

Go to `/admin` and fill in a title when uploading. Photos sharing the same title become one album group and can be swiped horizontally on the album page. Each group card supports adding photos, editing metadata, and deleting the whole group.

### QR code

Open the "QR code" page in the admin panel to see the code for your album address; download the PNG and use it in print. The code encodes your site root URL.

### Multi-language

Pick the languages you need under Settings → Languages. Once enabled, the upload and edit forms show title/category/description inputs for every non-default language, and a language switcher appears in the top-right corner of the album page.

### Inquiry notifications

Fill in whichever channels you need under Settings; several can be active at once:

- **WeCom group bot**: `https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=...`
- **DingTalk group bot**: `https://oapi.dingtalk.com/robot/send?access_token=...` (use the "custom keyword" security option and include "咨询" / "inquiry")
- **Feishu group bot**: `https://open.feishu.cn/open-apis/bot/v2/hook/...`
- **Email**: SMTP host, port (465 recommended), sender address, SMTP password and recipient list

Notifications are sent asynchronously; failures are written to the server log.

## Deployment

### Directory layout

```
/opt/e-album/
├── e-album               # binary
├── data/                 # SQLite database (auto-created, persist it)
└── static/uploads/       # uploaded photos (auto-created, persist it)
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
Environment=SESSION_SECRET=replace-with-a-fixed-random-string
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now e-album
```

### Nginx reverse proxy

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

> Behind HTTPS, `X-Forwarded-Proto` is used to build the album URL encoded in the QR code.

### Docker

```bash
docker build -t e-album .
docker run -d --name e-album -p 8080:8080 \
  -e SESSION_SECRET="$(openssl rand -hex 32)" \
  -v ealbum-data:/app/data \
  -v ealbum-uploads:/app/static/uploads \
  e-album
```

## Project layout

```
.
├── main.go              # entry: config, database, templates, static assets
├── config/              # environment variables and DSN
├── model/               # User / Photo / Consultation, language metadata
├── handler/             # album, upload, settings, login
├── middleware/          # session auth
├── router/              # route registration
├── service/             # group bots, SMTP mail, QR code
├── templates/           # server-side templates
└── static/              # CSS/JS (embedded at build) and uploads (runtime)
```

## Security notes

- The admin panel requires login; the session cookie uses `HttpOnly` + `SameSite=Lax`
- Upload limits: 20 MB per image, 200 MB per request, only jpg/jpeg/png/gif/webp
- Images are resized to a 2560 px longest edge and re-encoded as JPEG
- Always set a fixed `SESSION_SECRET` and change the default password in production

## License

[MITNC-1.0](LICENSE) — MIT terms for everyone except Anthropic, PBC and its affiliates. Source-available, not an OSI-approved open source license.