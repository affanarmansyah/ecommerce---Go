# 🐳 Docker Setup untuk GO-API

Panduan lengkap untuk menjalankan aplikasi GO-API menggunakan Docker dan Docker Compose.

## 📋 Prerequisites

Pastikan Anda sudah menginstall:
- Docker (versi 20.10 atau lebih baru)
- Docker Compose (versi 2.0 atau lebih baru)

Cek versi dengan:
```bash
docker --version
docker-compose --version
```

## 🚀 Quick Start

### 1. Clone dan Masuk ke Direktori Project
```bash
cd C:\GOLANG\GO-API
```

### 2. Build dan Jalankan Semua Services
```bash
docker-compose up --build
```

Atau jalankan di background:
```bash
docker-compose up -d --build
```

### 3. Cek Status Services
```bash
docker-compose ps
```

### 4. Akses Aplikasi
- API: http://localhost:8080
- PostgreSQL: localhost:5432
- Redis: localhost:6379

## 📦 Services yang Berjalan

| Service | Container Name | Port | Image |
|---------|---------------|------|-------|
| Go API | go-api-app | 8080 | Custom (built from Dockerfile) |
| PostgreSQL | go-api-postgres | 5432 | postgres:16-alpine |
| Redis | go-api-redis | 6379 | redis:7-alpine |

## 🛠️ Perintah Docker yang Berguna

### Melihat Logs
```bash
# Semua services
docker-compose logs -f

# Specific service
docker-compose logs -f app
docker-compose logs -f postgres
docker-compose logs -f redis
```

### Stop Services
```bash
docker-compose stop
```

### Start Services (tanpa rebuild)
```bash
docker-compose start
```

### Restart Services
```bash
docker-compose restart
```

### Stop dan Hapus Containers
```bash
docker-compose down
```

### Stop, Hapus Containers, dan Hapus Volumes (⚠️ Data akan hilang!)
```bash
docker-compose down -v
```

### Rebuild Tanpa Cache
```bash
docker-compose build --no-cache
docker-compose up -d
```

## 🔧 Troubleshooting

### 1. Port Sudah Digunakan
Jika port 5432, 6379, atau 8080 sudah digunakan:
- Stop service yang menggunakan port tersebut
- Atau ubah port di `docker-compose.yml`

```yaml
# Contoh mengubah port PostgreSQL
ports:
  - "5433:5432"  # Host:Container
```

### 2. Permission Denied (Linux/Mac)
```bash
sudo docker-compose up -d
```

### 3. Aplikasi Tidak Connect ke Database
Pastikan:
- Database service sudah healthy: `docker-compose ps`
- Environment variables sudah benar di `docker-compose.yml`
- Tunggu beberapa detik untuk healthcheck

### 4. Rebuild Setelah Mengubah Code
```bash
docker-compose up -d --build app
```

### 5. Masuk ke Container untuk Debug
```bash
# Masuk ke Go App container
docker exec -it go-api-app sh

# Masuk ke PostgreSQL container
docker exec -it go-api-postgres psql -U postgres -d go-api

# Masuk ke Redis container
docker exec -it go-api-redis redis-cli
```

## 🗄️ Database Management

### Connect ke PostgreSQL dari Host
```bash
# Menggunakan psql
psql -h localhost -p 5432 -U postgres -d go-api

# Password: affan17
```

### Connect ke Redis dari Host
```bash
redis-cli -h localhost -p 6379
```

### Backup Database
```bash
docker exec go-api-postgres pg_dump -U postgres go-api > backup.sql
```

### Restore Database
```bash
docker exec -i go-api-postgres psql -U postgres go-api < backup.sql
```

## 📊 Monitoring

### Cek Resource Usage
```bash
docker stats
```

### Cek Volume yang Digunakan
```bash
docker volume ls
```

### Inspect Volume
```bash
docker volume inspect go-api_postgres_data
docker volume inspect go-api_redis_data
```

## 🔐 Security Notes

**⚠️ PENTING untuk Production:**

1. Ubah password PostgreSQL di `docker-compose.yml`
2. Generate JWT secret baru (minimal 32 karakter)
3. Jangan commit file `.env` atau credentials ke Git
4. Gunakan Docker secrets atau environment variables yang secure
5. Enable SSL untuk PostgreSQL di production

## 🏗️ Architecture

```
┌─────────────────────────────────────────┐
│         Docker Network                   │
│         (go-api-network)                 │
│                                          │
│  ┌──────────┐  ┌──────────┐  ┌────────┐│
│  │  Go API  │  │PostgreSQL│  │ Redis  ││
│  │   App    │─▶│          │  │        ││
│  │  :8080   │  │   :5432  │  │ :6379  ││
│  └────┬─────┘  └──────────┘  └────────┘│
│       │                                  │
└───────┼──────────────────────────────────┘
        │
        ▼
   localhost:8080
```

## 📝 Development Workflow

### Mode Development dengan Hot Reload (Optional)
Untuk development dengan hot reload, Anda bisa menggunakan Air atau CompileDaemon. Modify Dockerfile dan docker-compose sesuai kebutuhan.

### Testing dengan Docker
```bash
# Run tests dalam container
docker-compose exec app go test ./...

# Run dengan coverage
docker-compose exec app go test -cover ./...
```

## 🎯 Next Steps

Setelah setup Docker berhasil:
1. ✅ Test API endpoints
2. ✅ Setup database migrations (jika ada)
3. ✅ Configure CI/CD pipeline
4. ✅ Add monitoring tools (Prometheus, Grafana)
5. ✅ Setup backup strategy

## 📞 Support

Jika ada masalah:
1. Cek logs: `docker-compose logs -f`
2. Cek status: `docker-compose ps`
3. Restart services: `docker-compose restart`
4. Rebuild: `docker-compose up -d --build`

---

**Happy Coding! 🚀**