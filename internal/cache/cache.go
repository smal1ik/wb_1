package cache

import (
	"log"
	"wb_1/internal/database"
)

var cache = make(map[string][]byte)
var orderKeys []string
var limitCache int

func InitCache(limit int) {
	if limit == 0 {
		limitCache = 100
	} else {
		limitCache = limit
	}
	log.Println("Cache initialized")
	restoreCache()
	log.Println("Cache restored")
}

func restoreCache() {
	orders, err := database.GetLastOrders(limitCache)
	if err != nil {
		log.Println("Failed restored cache from database", err)
		return
	}
	for _, order := range orders {
		cache[order.OrderId] = order.Data
		orderKeys = append(orderKeys, order.OrderId)
	}
}

func Set(orderId string, data []byte) {
	if _, exists := cache[orderId]; !exists {
		if len(orderKeys) >= limitCache {
			oldest := orderKeys[0]
			orderKeys = orderKeys[1:]
			delete(cache, oldest)
		}
		cache[orderId] = data
		orderKeys = append(orderKeys, orderId)
	}
}

func Get(orderId string) ([]byte, bool) {
	data, ok := cache[orderId]
	return data, ok
}
