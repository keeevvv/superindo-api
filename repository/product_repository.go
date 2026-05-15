package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/keeevvv/superindo-api/models"
	"github.com/redis/go-redis/v9"
)

type ProductRepository struct {
	DB *sql.DB
	Redis *redis.Client
}

func NewProductRepository(db *sql.DB, rdb *redis.Client) *ProductRepository {
	return &ProductRepository{DB: db, Redis: rdb}
}

func (r *ProductRepository) fetchFromDB(name, pType, sortBy, order string) ([]models.Product, error) {
	query := "SELECT id, name, type, price, created_at FROM products WHERE 1=1"
	var args []interface{}
	argCount := 1

	if name != "" {
		query += fmt.Sprintf(" AND name ILIKE $%d", argCount)
		args = append(args, "%"+name+"%")
		argCount++
	}


	if pType != "" {
		query += fmt.Sprintf(" AND type = $%d", argCount)
		args = append(args, pType)
		argCount++
	}

	
	allowedSortFields := map[string]string{
		"name":  "name",
		"price": "price",
		"date":  "created_at",
	}

	sortField, ok := allowedSortFields[sortBy]
	if !ok {
		sortField = "created_at" // Default sorting
	}

	if order != "desc" {
		order = "asc" // Default order
	}

	query += fmt.Sprintf(" ORDER BY %s %s", sortField, order)

	// Eksekusi
	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product

		err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Price, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepository) GetAllWithCache(name, pType, sortBy, order string) ([]models.Product, error) {
	ctx := context.Background()

	
	cacheKey := fmt.Sprintf("products:%s:%s:%s:%s", name, pType, sortBy, order)


	val, err := r.Redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var products []models.Product
		json.Unmarshal([]byte(val), &products)
		log.Println("Ambil dari REDIS")
		return products, nil
	}


	products, err := r.fetchFromDB(name, pType, sortBy, order)
	if err != nil {
		return nil, err
	}

	
	jsonData, _ := json.Marshal(products)
	r.Redis.Set(ctx, cacheKey, jsonData, 5*time.Minute)

	log.Println("Ambil dari DATABASE")
	return products, nil
}

func (r *ProductRepository) Create(p models.Product) error {
	query := `
		INSERT INTO products (name, type, price) 
		VALUES ($1, $2, $3)`
	
	_, err := r.DB.Exec(query, p.Name, p.Type, p.Price)

	r.ClearProductCache()
	return err
}

func (r *ProductRepository) ClearProductCache() {
	ctx := context.Background()
	

	iter := r.Redis.Scan(ctx, 0, "products:*", 0).Iterator()
	
	for iter.Next(ctx) {
		err := r.Redis.Del(ctx, iter.Val()).Err()
		if err != nil {
			log.Printf("Gagal menghapus cache key %s: %v", iter.Val(), err)
		}
	}

	if err := iter.Err(); err != nil {
		log.Printf("Error saat scanning redis keys: %v", err)
	} else {
		log.Println(">>> CACHE DIBERSIHKAN (DATABASE UPDATED)")
	}
}