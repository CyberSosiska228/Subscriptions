package main

import (
	"context"
	"log"
	"os"

	_ "online-subscriptions/docs"
	"online-subscriptions/internal/config"

	"github.com/jackc/pgx/v5"
)

// @title Subscription Service API
// @version 1.0
// @description REST API для агрегации подписок пользователей
// @host localhost:8080
// @BasePath /api/v1
// @in header
func main() {
	conf, err := config.Load()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	conn, err := pgx.Connect(ctx, conf.DB.Dbstr)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	app := application{
		conf: conf,
		db:   conn,
	}

	if err := app.run(app.mount()); err != nil {
		log.Printf("Server faild, err: %s", err)
		os.Exit(1)
	}
}
