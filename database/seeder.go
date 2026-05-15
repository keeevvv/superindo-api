package database

import (
	"database/sql"
	"log"
	"os"
)


func Seed(db *sql.DB) {

    var count int
    err := db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
    if err != nil {
        log.Fatalf("Gagal cek jumlah data: %v", err)
    }

    if count > 0 {
        log.Println("Database sudah ada isinya, skip seeder.")
        return
    }

    content, _ := os.ReadFile("database/seeders/products_seeder.sql")
    _, err = db.Exec(string(content))
    if err != nil {
        log.Fatalf("Gagal menjalankan seeder: %v", err)
    }

    log.Println("Seeder berhasil dijalankan untuk pertama kali!")
}