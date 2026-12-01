# FABD NEWSH Standalone Service

Service terpisah untuk produk API **NEWSH**. Service ini tidak memiliki koneksi ke database Developer Portal maupun `JWT_SECRET`.

Setiap request ke `/api/v1/newsh/*` diverifikasi secara real-time ke Auth Service milik Developer Portal melalui `AUTH_INTROSPECT_URL` (`POST /api/v1/oauth/introspect`).

## Menjalankan Service

```powershell
cd "c:\Users\Falih\Documents\Developer Page\fabd-newsh-service"
go run ./cmd/server
```

Default server berjalan di `http://localhost:8082`.
