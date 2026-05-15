package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/keeevvv/superindo-api/models"
	"github.com/keeevvv/superindo-api/repository"
)


type ProductController struct {
	Repo *repository.ProductRepository
}

func (c *ProductController) GetProducts(w http.ResponseWriter, r *http.Request) {
	
	searchName := r.URL.Query().Get("name")
	productType := r.URL.Query().Get("type")
	sortBy := r.URL.Query().Get("sort_by")
	order := r.URL.Query().Get("order")

	products, err := c.Repo.GetAllWithCache(searchName, productType, sortBy, order)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Gagal mengambil data"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}


func (c *ProductController) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var p models.Product
	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Data tidak valid"})
		return
	}

	if p.Name == ""  {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Nama produk tidak boleh kosong"})
		return
	}

	if p.Price <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Harga produk harus lebih besar dari nol"})
		return
	}

	if !p.Type.IsValid(){
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Tipe produk tidak valid"})
		return
	}

	err = c.Repo.Create(p)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Gagal menyimpan data"})
		return
	}

	

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Produk berhasil ditambahkan"})



}