package bootstrap

import (
	"ecommerce-app/internal/config"
	"log"

	orderHttp "ecommerce-order/internals/delivery/http"
	orderRepository "ecommerce-order/internals/repository"
	orderUsecase "ecommerce-order/internals/usecase"
	"ecommerce-product/internals/client"
	productHttp "ecommerce-product/internals/delivery/http"
	productRepo "ecommerce-product/internals/repository"
	productUsecase "ecommerce-product/internals/usecase"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	// auto migrate // tidak menggunakan migration
	// agar simple dan cepat
	orderDomain "ecommerce-order/internals/domain"
	productDomain "ecommerce-product/internals/domain"
)

func StartApp() {
	dbConfig := config.LoadConfig()
	db,err := gorm.Open(postgres.New(postgres.Config{
		DSN: dbConfig.GetDSN(),
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err!=nil{
		log.Fatalf("Critical: Gagal terkoneksi ke database: %v", err)
	}
	log.Println("Database automigration...")
	if err := db.AutoMigrate(&productDomain.Product{}, &orderDomain.Order{}); err!=nil{
		log.Fatalf("Critical: Gagal melakukan migrasi database: %v", err)
	}

	// Product
	prodRepository := productRepo.NewProductRepository(db)
	prodUsecase := productUsecase.NewProductUsecase(prodRepository)

	// productClient
	prodClient := client.NewProductClientImpl(prodUsecase)
	// order
	orderRepository := orderRepository.NewOrderRepository(db)
	orderUsecase := orderUsecase.NewOrderUsecase(orderRepository, prodClient)
	// gin
	r := gin.Default()
	r.Use(productHttp.ErrorHandler())
	productHttp.RegisterRoutes(r, prodUsecase)
	orderHttp.RegisterRoutes(r, orderUsecase)
	log.Println("Aplikasi Modular Monolith berjalan di port :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Gagal menyalakan HTTP Server: %v", err)
	}
}