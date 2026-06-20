# Modular Monolith

![structure_folder](structure.png)

- Cara ini mengadoksi dari Programmer Zaman Now, hanya implementasinya menggunakan Golang
- Kode ini simple, karena hanya uji coba
- Product akan di lepas dari project nantinya dan dijalankan di docker

- di Golang menggunakan workspace
- `go work init`
- `go work use` nama module

```bash
git init
go work init
# Buat folder dan inisialisasi module
mkdir ecommerce-product-client && cd ecommerce-product-client && go mod init ecommerce-product-client && cd ..
mkdir ecommerce-product && cd ecommerce-product && go mod init ecommerce-product && cd ..
mkdir ecommerce-order && cd ecommerce-order && go mod init ecommerce-order && cd ..
mkdir ecommerce-app && cd ecommerce-app && go mod init ecommerce-app && cd ..
# Daftarkan semua ke workspace
go work use ./ecommerce-product-client ./ecommerce-product ./ecommerce-order ./ecommerce-app
```

### install Gin dan Gorm

```bash
# product install gin dan gorm
cd ecommerce-product
go get -u github.com/gin-gonic/gin
go get -u gorm.io/gorm
go get -u gorm.io/driver/postgres

# order kita butuh gin, gorm
cd ecommerce-order
go get -u github.com/gin-gonic/gin
go get -u gorm.io/gorm
go get -u gorm.io/driver/postgres

# app utama
cd ../ecommerce-app
go get -u github.com/gin-gonic/gin
go get -u gorm.io/gorm
go get -u gorm.io/driver/postgres
```

- pada ecommerce-products dan ecommerce-order, kita tidak bisa menggunakan folder internal
- karena ada pembatasan dari Go, jika menggunakan folder `internal`
- jadi kita ganti dengan `internals` agar bisa di gunakan oleh package lainnya.

```bash
set DB_HOST=localhost
set DB_PORT=5432
set DB_NAME=ecommerce_order_db
set PRODUCT_SERVICE_URL=http://localhost:8081

go run main.go
```
