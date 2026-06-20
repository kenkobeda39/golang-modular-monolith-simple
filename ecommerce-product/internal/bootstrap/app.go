package bootstrap

import (
	"ecommerce-product/internal/config"
	productHttp "ecommerce-product/internals/delivery/http"
	productDomain "ecommerce-product/internals/domain"
	productRepository "ecommerce-product/internals/repository"
	productUsecase "ecommerce-product/internals/usecase"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func StartApp() {
	dbConfig := config.LoadDBConfig()
	
	var db *gorm.DB
	var err error

	// ---- MEKANISME RETRY LOOP TAHAN BANTING ----
	for i := 1; i <= 5; i++ {
		log.Printf("[Product Service] Mencoba menghubungkan ke database (Percobaan %d/5)...", i)
		
		db, err = gorm.Open(postgres.New(postgres.Config{
			DSN: dbConfig.GetDSN(),
		}), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		
		if err == nil {
			break // Sukses terhubung, keluar dari loop!
		}
		
		log.Printf("[Product Service] Database belum siap, mencoba lagi dalam 2 detik... Eror: %v", err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Product Service Gagal terkoneksi ke database setelah 5 percobaan: %v", err)
	}
	// --------------------------------------------

	if err := db.AutoMigrate(&productDomain.Product{}); err != nil {
		log.Fatalf("Product Service Gagal migrasi: %v", err)
	}
	
	prodRepository := productRepository.NewProductRepository(db)
	prodUsecase := productUsecase.NewProductUsecase(prodRepository)

	r := gin.Default()
	r.Use(productHttp.ErrorHandler())
	productHttp.RegisterRoutes(r, prodUsecase)
	
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = ":8081"
	}

	log.Printf("Microservice Product berjalan di port %s", port)
	if err := r.Run(port); err != nil {
		log.Fatalf("Gagal menyalakan server Product: %v", err)
	}
}