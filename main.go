package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/keeevvv/superindo-api/config"
	"github.com/keeevvv/superindo-api/controllers"
	"github.com/keeevvv/superindo-api/database"
	"github.com/keeevvv/superindo-api/repository"
	"github.com/keeevvv/superindo-api/routes"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Gagal memuat file .env")
	}

	db, err := config.ConnectDB()
	rdb := config.ConnectRedis()
	if err != nil {
		log.Fatal("Gagal koneksi database:", err)
	}


	defer db.Close()

	database.RunMigrations(db)
	database.Seed(db)

	repo := repository.NewProductRepository(db, rdb)
	ctrl := &controllers.ProductController{Repo: repo}
	
	mux := http.NewServeMux()
	routes.MapProductRoutes(mux, ctrl)

	log.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", mux)

}