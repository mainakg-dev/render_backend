package main

import (
	"context"
	"log"
	"net/http"
	"os"

	router "github.com/mainakg-dev/renderx"
	"github.com/mainakg-dev/renderx/db"
	"github.com/mainakg-dev/renderx/db/sqlc"
)

func main() {

	ctx := context.Background()

	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	queries := sqlc.New(pool)

	router := router.NewRouter(queries)

	log.Println("API listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
