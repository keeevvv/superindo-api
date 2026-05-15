package models

import "time"

type ProductType string

const (
	TypeSayuran ProductType = "Sayuran"
	TypeProtein ProductType = "Protein"
	TypeBuah    ProductType = "Buah"
	TypeSnack   ProductType = "Snack"
)

type Product struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Type      ProductType    `json:"type"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
}

func (t ProductType) IsValid() bool {
	switch t {
	case TypeSayuran, TypeProtein, TypeBuah, TypeSnack:
		return true
	}
	return false
}