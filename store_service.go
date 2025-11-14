package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

type StoreService struct {
	DB    *pgxpool.Pool
	Cache *redis.Client
}

func NewStoreService(db *pgxpool.Pool, cache *redis.Client) *StoreService {
	return &StoreService{DB: db, Cache: cache}
}

func (s *StoreService) FetchProducts(ctx context.Context) ([]Product, error) {
	cacheKey := "products:list"

	// 1. Try cache first
	cached, err := s.Cache.Get(ctx, cacheKey).Result()
	if err == nil {
		var products []Product
		if err := json.Unmarshal([]byte(cached), &products); err == nil {
			return products, nil
		}
	}

	// 2. Fallback to DB
	rows, err := s.DB.Query(ctx, `
		SELECT id, name, price, quantity 
		FROM products 
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Quantity); err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	// 3. Cache the result
	bytes, _ := json.Marshal(products)
	s.Cache.Set(ctx, cacheKey, bytes, 5*time.Minute)

	return products, nil
}
