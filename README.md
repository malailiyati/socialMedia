# 📱 Social Media Backend

Backend untuk aplikasi **Social Media Web App**.  
Dibangun menggunakan **Go + Gin** dengan **PostgreSQL** sebagai database, serta **Redis** untuk caching.  
Menyediakan REST API untuk autentikasi, manajemen profil, postingan (teks/gambar), follow/unfollow, interaksi (like & comment), hingga notifikasi.

---

## 🔧 Tech Stack

- [Go](https://go.dev/) – Backend language
- [Gin](https://gin-gonic.com/) – HTTP web framework
- [PostgreSQL](https://www.postgresql.org/) – Database
- [Redis](https://redis.io/) – In-memory cache
- [Docker](https://www.docker.com/) – Containerization
- [JWT](https://jwt.io/) – Authentication

---

## 🌱 Environment

Buat file `.env` di folder `backend` dengan isi seperti berikut:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=socialMedia

# Redis
RDBHOST=localhost
RDBPORT=6379
RDBUSER=
RDBPASS=

# App
APP_PORT=8080
JWT_SECRET=supersecretkey
JWT_ISSUER=socialMedia
```

---

## 🚀 Installation

1. **Clone Repository**

```bash
git clone https://github.com/malailiyati/socialMedia.git
cd socialMedia-backend
```

2. **Setup Environment**

```bash
cp .env.example .env
```

3. **Jalankan Secara Lokal**

```bash
go run main.go
```

4. **(Opsional) Jalankan dengan Docker**

```bash
docker build -t socialmedia-app .
docker run -p 8080:8080 socialmedia-app
```

---

## 📌 Features

1. **User & Profile**

   - Register & Login dengan JWT
   - Profil user (nama, avatar, bio)

2. **Postingan**

   - Buat post (teks, gambar, atau keduanya)
   - Post populer dengan banyak interaksi

3. **Interaksi**

   - Like & Comment
   - Follow

4. **Optimisasi**
   - Caching dengan Redis

---

## 📡 API Endpoints

### Auth

- `POST /auth/register` → Register user
- `POST /auth/login` → Login & dapatkan JWT

### Users & Profile

- `GET /users` → Get user profile
- `PUT /users` → Update profile

### Posts

- `POST /posts` → Create new post

### Interactions

- `POST /interaction` → Like a post
- `POST /interaction` → Comment on a post
- `POST /follow` → Follow user

---

## 🗄️ Database

ERD: [https://dbdiagram.io/d/Social-Media-68dc5662d2b621e422acf6d2]()

---

## 📜 License

- MIT License
- Copyright (c) 2025 Social Media

---

# 👤 Contact Info

- Author: Ma'la Iliyati
- Email: malailiyati107@gmail.com

---

# 🔗 Related Project

-
