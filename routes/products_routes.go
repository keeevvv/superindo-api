package routes

import (
	"net/http"

	"github.com/keeevvv/superindo-api/controllers"
)

func MapProductRoutes(mux *http.ServeMux, ctrl *controllers.ProductController) {

	mux.HandleFunc("GET /products", ctrl.GetProducts)

	mux.HandleFunc("POST /products", ctrl.CreateProduct)
}