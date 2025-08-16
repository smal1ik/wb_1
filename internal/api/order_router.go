package api

import (
	"github.com/go-chi/chi/v5"
	"log"
	"net/http"
	"wb_1/internal/cache"
	db "wb_1/internal/database"
)

func GetOrderHandler(w http.ResponseWriter, r *http.Request) {
	orderId := chi.URLParam(r, "orderId")
	log.Println("orderId:", orderId)

	order, ok := cache.Get(orderId)
	if !ok {
		result, err := db.GetOrder(orderId)
		if err != nil {
			http.Error(w, "Order not found", http.StatusNotFound)
			log.Println("Order not found", err)
			return
		}
		order = result
	}

	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(order)
}

func OrderRouter() chi.Router {
	r := chi.NewRouter()
	r.Get("/order/{orderId}", GetOrderHandler)
	return r
}
