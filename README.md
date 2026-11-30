<div align="center">

<img src="web/logo.png" width="112" alt="Plugin OCR logo">

# Plugin OCR

**เสียบเอกสารเข้าไป ได้ข้อความออกมา**

OCR server สำหรับเอกสารภาษาไทย ไฟล์เดียวจบ รับรูปภาพหรือ PDF แล้วคืนเป็น Markdown, ข้อความล้วน หรือ JSON

<br>

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v2-1b2f5c?style=for-the-badge&logo=go&logoColor=white)
![Tailwind CSS](https://img.shields.io/badge/Tailwind-v4-38BDF8?style=for-the-badge&logo=tailwindcss&logoColor=white)
![Thai](https://img.shields.io/badge/ภาษาไทย-รองรับ-5fb4ff?style=for-the-badge)

[ภาพรวม](#ภาพรวม) &nbsp;·&nbsp; [เริ่มต้นใช้งาน](#เริ่มต้นใช้งาน) &nbsp;·&nbsp; [API](#api) &nbsp;·&nbsp; [ตั้งค่า](#ตั้งค่า) &nbsp;·&nbsp; [Production](#ติดตั้งบน-production)

<br>

<img src="web/hero.jpg" width="100%" alt="Plugin OCR">

</div>

<br>

## ภาพรวม

<table>
<tr>
<td width="50%" valign="top">

**อ่านไทยได้คม**<br>
ภาพเล็กถูกขยายให้ด้านยาวเท่า A4 ที่ 300 dpi ก่อนอ่าน (สูงสุด 4 เท่า) ตัวอักษรตัวเล็กก็ไม่หลุด

</td>
<td width="50%" valign="top">

**รับได้แทบทุกไฟล์**<br>
JPG, PNG, GIF, BMP, TIFF, WebP และ PDF หลายหน้า ขนาดสูงสุด 50 MB

</td>
</tr>
<tr>
<td valign="top">

**ผลลัพธ์ 3 รูปแบบ**<br>
`md` สำหรับคนอ่าน, `text` สำหรับค้นหา, `json` พร้อมพิกัดทุกบรรทัดสำหรับระบบอื่น

</td>
<td valign="top">

**Single binary**<br>
หน้าเว็บ รูป และโลโก้ ฝังอยู่ในไฟล์โปรแกรม คัดลอกไฟล์เดียวไปวางก็รันได้

</td>
</tr>
</table>

### ทำงานอย่างไร

```mermaid
flowchart LR
    A[รูปภาพ / PDF] -->|POST /ocr| B[Plugin OCR<br><sub>Go + Fiber</sub>]
    B --> C{ภาพเล็ก<br>กว่า A4?}
    C -->|ใช่| D[ขยายเป็น 300 dpi]
    C -->|ไม่| E
    D --> E[AksonOCR]
    E --> F[Markdown]
    E --> G[Text]
    E --> H[JSON + พิกัด]
```

> [!NOTE]
> ตัวอ่านข้อความจริงคือ **AksonOCR** ซึ่ง Plugin OCR เรียกผ่าน command line งาน OCR ทำทีละงาน เพราะแต่ละงานโหลดโมเดลราว 1.3 GB request ที่เข้ามาพร้อมกันจะต่อคิวรอ

<br>

## เริ่มต้นใช้งาน

ต้องมี **Go 1.26+** และติดตั้ง **AksonOCR** ไว้แล้ว

```bash
git clone https://github.com/EndFroZen/Plugin_OCR.git
cd Plugin_OCR
cp .env.example .env
go run .
```

เปิด `http://localhost:3000` แล้วลากไฟล์ใส่ได้ทันที

```bash
go test ./...   # รันชุดทดสอบ
```

<br>

## API

```http
POST /ocr
Content-Type: multipart/form-data
```

| ฟิลด์ | ชนิด | | คำอธิบาย |
|:--|:--|:--|:--|
| `image` | file | จำเป็น | รูปภาพหรือ PDF |
| `format` | string | ไม่บังคับ | `md` (ค่าเริ่มต้น) · `text` · `json` |

**ตัวอย่าง**

```bash
curl -H "Authorization: Bearer $API_KEY" -F image=@invoice.pdf -F format=md http://localhost:3000/ocr
```

```json
{ "text": "# ใบแจ้งหนี้\n...", "format": "md" }
```

เมื่อขอ `format=json` จะได้ JSON ของ AksonOCR โดยตรง ประกอบด้วย `pages`, `blocks`, `lines` และ `boxes` (พิกัดของแต่ละบรรทัด)

```bash
curl -i -H "Authorization: Bearer $API_KEY" -F image=@receipt.jpg -F format=json http://localhost:3000/ocr
```

> [!NOTE]
> ภาพเล็กจะถูกขยายก่อน OCR พิกัดใน `boxes` จึงอ้างอิงกับภาพที่ขยายแล้ว ทุก response มี header `X-OCR-Scale` บอกอัตราขยาย ให้**หารพิกัดด้วยค่านี้**เพื่อได้พิกัดบนภาพต้นฉบับ (PDF และภาพที่ใหญ่พออยู่แล้วจะได้ `1`)
>
> ถ้า `pages[].rotation` ไม่ใช่ `0` แปลว่า AksonOCR หมุนหน้าก่อนอ่าน พิกัดจะอ้างอิงกับหน้าที่หมุนแล้ว (เช่น `180` ต้องแปลง `x → width − x`, `y → height − y`) ภาพที่มีข้อความน้อยมากอาจถูกตรวจทิศผิด

**รหัสสถานะ**

| Code | ความหมาย |
|:--:|:--|
| `200` | สำเร็จ |
| `400` | ไม่มีฟิลด์ `image` หรือ `format` ไม่ถูกต้อง |
| `401` | ไม่มี header `Authorization: Bearer <API_KEY>` หรือ key ไม่ถูกต้อง |
| `413` | ไฟล์ใหญ่เกิน 50 MB |
| `500` | AksonOCR ทำงานผิดพลาด (มีข้อความ error แนบมา) |

<br>

## ตั้งค่า

โปรแกรมอ่านไฟล์ `.env` จากโฟลเดอร์ที่รัน ค่าที่ตั้งไว้ใน environment จริงจะใช้ก่อนค่าในไฟล์เสมอ

| ตัวแปร | ค่าเริ่มต้น | คำอธิบาย |
|:--|:--|:--|
| `PORT` | `3000` | พอร์ตที่เซิร์ฟเวอร์ฟัง |
| `AKSONOCR_PATH` | `aksonocr` | ตำแหน่งโปรแกรม AksonOCR ถ้าไม่อยู่ใน `PATH` |
| `API_KEY` | _(ว่าง)_ | key ที่ `POST /ocr` ต้องส่งมาใน `Authorization: Bearer` ถ้าว่างจะเปิดให้ทุกคนใช้ (ใช้ตอน dev เท่านั้น) สร้างด้วย `openssl rand -hex 32` |

```bash
PORT=8080 go run .   # override ชั่วคราวโดยไม่ต้องแก้ไฟล์
```

> [!TIP]
> `.env` อยู่ใน `.gitignore` แล้ว ให้ commit เฉพาะ `.env.example`

<br>

## ติดตั้งบน Production

สูตรมาตรฐาน: **Ubuntu/Debian + systemd + Caddy** (HTTPS อัตโนมัติ)

```
 Internet ──443──▶ Caddy ──127.0.0.1:3000──▶ plugin-ocr ──exec──▶ aksonocr
                   (TLS)                     (systemd)             (Python venv)
```

**สเปกขั้นต่ำ** &nbsp; RAM 4 GB &nbsp;·&nbsp; Python 3.10+ &nbsp;·&nbsp; พื้นที่ดิสก์สำหรับโมเดลจาก Hugging Face

<details open>
<summary><b>1 &nbsp; สร้าง user สำหรับ service</b></summary>

```bash
sudo useradd --system --create-home --home-dir /opt/plugin-ocr --shell /usr/sbin/nologin ocr
```
</details>

<details open>
<summary><b>2 &nbsp; ติดตั้ง AksonOCR</b></summary>

ใช้ [AksonOCR-Lite](https://github.com/Remtir/AksonOCR-Lite) (ต้องมี Python 3.10+ ไม่ต้องลง PyTorch หรือ system package เพิ่ม) ติดตั้งจาก GitHub ลง virtualenv ของ user `ocr`

```bash
sudo apt install -y python3-venv git
sudo -u ocr python3 -m venv /opt/plugin-ocr/venv
sudo -u ocr /opt/plugin-ocr/venv/bin/pip install git+https://github.com/Remtir/AksonOCR-Lite
```

ทดสอบหนึ่งรอบ (ครั้งแรกจะดาวน์โหลดโมเดลราว 330 MB จาก Hugging Face)

```bash
sudo -u ocr HF_HOME=/opt/plugin-ocr/hf-cache \
  /opt/plugin-ocr/venv/bin/aksonocr sample.png -f text
```
</details>

<details open>
<summary><b>3 &nbsp; Build และส่งขึ้น server</b></summary>

Cross-compile จากเครื่องไหนก็ได้ server ไม่ต้องมี Go

```bash
GOOS=linux GOARCH=amd64 go build -o plugin-ocr .
scp plugin-ocr user@server:/tmp/
```

<sub>Windows PowerShell: <code>$env:GOOS="linux"; $env:GOARCH="amd64"; go build -o plugin-ocr .</code></sub>

```bash
# บน server
sudo install -o root -g root -m 755 /tmp/plugin-ocr /usr/local/bin/plugin-ocr
```
</details>

<details open>
<summary><b>4 &nbsp; ไฟล์ตั้งค่าและ systemd</b></summary>

`/opt/plugin-ocr/.env`

```ini
PORT=3000
AKSONOCR_PATH=/opt/plugin-ocr/venv/bin/aksonocr
HF_HOME=/opt/plugin-ocr/hf-cache
API_KEY=<ผลจาก openssl rand -hex 32>
```

```bash
sudo chown root:ocr /opt/plugin-ocr/.env && sudo chmod 640 /opt/plugin-ocr/.env
```

`/etc/systemd/system/plugin-ocr.service`

```ini
[Unit]
Description=Plugin OCR
After=network.target

[Service]
User=ocr
Group=ocr
WorkingDirectory=/opt/plugin-ocr
ExecStart=/usr/local/bin/plugin-ocr
EnvironmentFile=/opt/plugin-ocr/.env
Restart=on-failure
RestartSec=5

NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/plugin-ocr

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now plugin-ocr
journalctl -u plugin-ocr -f
```

ปิดพอร์ตแอปจากภายนอก เปิดเฉพาะ SSH และเว็บ

```bash
sudo ufw allow OpenSSH && sudo ufw allow 80,443/tcp && sudo ufw enable
```
</details>

<details open>
<summary><b>5 &nbsp; Caddy reverse proxy</b></summary>

ติดตั้ง Caddy ตาม [คู่มือทางการ](https://caddyserver.com/docs/install) แล้วแก้ `/etc/caddy/Caddyfile`

```caddy
ocr.example.com {
	encode gzip
	reverse_proxy 127.0.0.1:3000
}
```

```bash
sudo systemctl reload caddy
```

ชี้ DNS ของโดเมนมาที่ server ก่อน แล้ว Caddy จะออกใบรับรอง HTTPS ให้เอง ค่าเริ่มต้นของ Caddy ไม่จำกัดขนาดไฟล์และไม่ตัด request ที่ใช้เวลานาน จึงไม่ต้องตั้งเพิ่ม

> [!IMPORTANT]
> ถ้าเปลี่ยน `PORT` ต้องแก้พอร์ตใน `reverse_proxy` ให้ตรงกันด้วย
</details>

<details>
<summary><b>ทางเลือก &nbsp; ใช้ nginx แทน Caddy</b></summary>

```nginx
server {
    server_name ocr.example.com;
    client_max_body_size 50m;     # ตรงกับ BodyLimit ของแอป
    proxy_read_timeout 600s;      # PDF หลายหน้าใช้เวลานาน

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

```bash
sudo certbot --nginx -d ocr.example.com
```
</details>

### อัปเดตเวอร์ชัน

```bash
GOOS=linux GOARCH=amd64 go build -o plugin-ocr . && scp plugin-ocr user@server:/tmp/
# บน server
sudo install -m 755 /tmp/plugin-ocr /usr/local/bin/plugin-ocr && sudo systemctl restart plugin-ocr
```

<br>

## ความปลอดภัย

> [!WARNING]
> Plugin OCR **ไม่มีระบบยืนยันตัวตน** ใครเข้าถึง URL ได้ก็ส่งไฟล์มาได้ ถ้าเปิดสู่สาธารณะ ให้เพิ่ม `basic_auth` ใน Caddy หรือจำกัด IP

- ไฟล์ที่อัปโหลดเขียนลงโฟลเดอร์ชั่วคราวและถูกลบทันทีหลังอ่านเสร็จ
- systemd unit ด้านบนจำกัดสิทธิ์ให้เขียนได้เฉพาะ `/opt/plugin-ocr`
- หน้าเว็บโหลด Tailwind และฟอนต์จาก CDN ส่วน API ไม่พึ่งอินเทอร์เน็ต

<br>

## โครงสร้างโปรเจกต์

```
Plugin_OCR
├── main.go          เซิร์ฟเวอร์ Fiber · ขยายภาพ · เรียก AksonOCR · โหลด .env
├── main_test.go     ทดสอบการขยายภาพและการอ่าน .env
├── .env.example     ต้นแบบไฟล์ตั้งค่า
└── web/             ฝังเข้าไฟล์โปรแกรมด้วย go:embed
    ├── index.html   หน้าเว็บ (Tailwind)
    ├── hero.jpg     ภาพหน้าแรก
    └── logo.png     โลโก้
```

<br>

<div align="center">
<sub>Built with Go &nbsp;·&nbsp; Powered by AksonOCR</sub>
</div>
