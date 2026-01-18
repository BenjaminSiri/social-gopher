package main

import (
	"log"

	"github.com/BenjaminSiri/social-gopher/internal/db"
	"github.com/BenjaminSiri/social-gopher/internal/env"
	"github.com/BenjaminSiri/social-gopher/internal/store"
)

func main() {
	addr := env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost:5433/social_gopher?sslmode=disable")
	conn, err := db.New(addr, 3, 3, "15m")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	store := store.NewStorage(conn)

	db.Seed(store)
}
