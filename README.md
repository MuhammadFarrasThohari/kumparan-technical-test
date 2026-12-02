# How To Run
Run this script and wait until server start. It will take a while because it also seed the database with one million articles data and skew author relationship
```sh
docker compose up --build
```

# How To Run Test
The test is in controller folder
```sh
go test -v ./controller
```



# Menjalankan dengan Docker Compose

Pastikan Docker dengan Compose tersedia, lalu dari root proyek jalankan:

```sh
docker compose up --build
```

Pada inisialisasi pertama, Compose membuat database `article_bench`, menjalankan
`migrations/001_init.sql`, lalu menjalankan `scripts/seed.sql`. Seed mengisi
sekitar satu juta artikel sehingga proses awal dapat memerlukan beberapa menit.
API baru dimulai setelah PostgreSQL sehat dan proses inisialisasi selesai.

Endpoint tersedia di `http://localhost:3000/articles/`.

Data PostgreSQL disimpan di volume `postgres_data`. Init dan seed hanya berjalan
saat volume database masih kosong. Untuk menghapus database beserta seluruh data
dan menginisialisasi ulang dari awal:

```sh
docker compose down -v
docker compose up --build
```
