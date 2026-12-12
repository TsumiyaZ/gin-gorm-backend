# CORS Playground (cors-test)

ชุด HTML / CSS / JS สำหรับทดสอบ **Cross-Origin Resource Sharing** กับ API ของโปรเจกต์นี้ (Gin, พอร์ต `8888`)

หน้าเว็บจะต้องถูกเสิร์ฟจาก **คนละ origin** กับ API เช่น หน้าเว็บอยู่ที่ `http://localhost:3000` แล้วยิงไปที่ `http://localhost:8888`

> ⚠️ อย่าเปิด `index.html` ด้วย `file://` โดยตรง เพราะ origin จะกลายเป็น `null` และผลการทดสอบจะไม่ตรงกับของจริง

---

## วิธีรัน

### 1) รัน API (terminal แรก)

```bash
go run .
```

ตรวจสอบว่า API ทำงาน:

```bash
curl http://localhost:8888/ping
# {"message":"pong"}
```

### 2) เสิร์ฟโฟลเดอร์นี้ที่พอร์ตอื่น (terminal ที่สอง)

เลือกวิธีใดวิธีหนึ่ง:

```bash
# ใช้ Python
python -m http.server 3000
```

```bash
# หรือใช้ Node
npx serve -l 3000 .
```

### 3) เปิดเบราว์เซอร์

```
http://localhost:3000/cors-test/
```

> ถ้ารัน `python -m http.server 3000` จาก **root ของโปรเจกต์** ให้เปิด path `/cors-test/`
> ถ้ารันจาก **ในโฟลเดอร์ `cors-test`** ให้เปิด `http://localhost:3000/` ได้เลย

---

## สิ่งที่หน้าเว็บนี้ทดสอบ

| Test case | ชนิดคำขอ | สิ่งที่ควรเห็น (ค่า config ปัจจุบัน) |
| --- | --- | --- |
| `GET /ping` | Simple request | ผ่าน ได้ `200` และอ่าน JSON ได้ |
| `GET /users/email/:email` | Simple request | ผ่านถ้ามี email นั้นในฐานข้อมูล (ไม่พบ = `404` แต่ CORS ยังผ่าน) |
| `POST /auth/login` | Preflight (OPTIONS → POST) | ผ่านถ้า credentials ถูกต้อง, ผิด = `401` แต่ CORS ยังผ่าน |
| `GET /ping` + `X-Debug` | Preflight | **ถูกบล็อก** เพราะ `X-Debug` ไม่ได้อยู่ใน `AllowHeaders` |
| `OPTIONS /auth/login` | Manual preflight | เห็น header `Access-Control-Allow-*` ที่ server ตอบ |
| `GET /ping` ด้วย `credentials: include` | Preflight + credentials | **ถูกบล็อก** เพราะ `AllowOrigins: "*"` ใช้กับ credentials ไม่ได้ |
| `GET /ping` ด้วย `mode: no-cors` | Opaque | ได้ response แบบ opaque (`status 0`, อ่าน header/body ไม่ได้) |

ค่าที่ใช้อยู่ตอนนี้อยู่ใน `system/router.go`:

```go
AllowOrigins:     []string{"*"},
AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
ExposeHeaders:    []string{"Content-Length"},
AllowCredentials: false,
```

---

## ลองแก้ config เพื่อดูความต่าง

แก้ที่ `system/router.go` แล้วรีสตาร์ท API (`Ctrl+C` แล้ว `go run .` ใหม่)

1. **ให้ `X-Debug` ผ่าน**
   ```go
   AllowHeaders: []string{"Origin", "Content-Type", "Authorization", "X-Debug"},
   ```

2. **ให้ credentials ผ่าน** (ต้องระบุ origin จริง ห้ามใช้ `*`)
   ```go
   AllowOrigins:     []string{"http://localhost:3000"},
   AllowCredentials: true,
   ```

3. **จำกัด origin** แล้วลองเปลี่ยนหน้าเว็บไปพอร์ตอื่น เช่น `3000` → `5500`
   ```go
   AllowOrigins: []string{"http://localhost:3000"},
   ```
   ทุก request จากพอร์ตอื่นจะถูกบล็อกทันที

4. **ตัด method ออก** แล้วลอง login
   ```go
   AllowMethods: []string{"GET", "OPTIONS"},
   ```
   preflight ของ `POST /auth/login` จะล้มเหลว

---

## ข้อสังเกต

- CORS เป็นกฎฝั่ง **เบราว์เซอร์** — `curl` / Postman ยิงข้าม origin ได้เสมอ เพราะไม่ได้บังคับ CORS
- `fetch` ที่ถูกบล็อกจะโยน `TypeError: Failed to fetch` โดย JS **อ่านสาเหตุจริงไม่ได้** ต้องดูที่ DevTools → Console / Network
- Header ฝั่ง response ที่ JS อ่านได้มีแค่ safelisted header + ที่อยู่ใน `ExposeHeaders` เท่านั้น (ในหน้านี้จึงเห็น `content-length` เพิ่มมา)
- `mode: "no-cors"` ไม่ได้หมายความว่า "ปิด CORS" แต่หมายถึง "ไม่ต้องอ่าน response" — ได้ opaque response กลับมาแทน
