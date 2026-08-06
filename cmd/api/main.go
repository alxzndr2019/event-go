package main

import (
	"context"
	"log"

	"events-go/internal/config"
	"events-go/internal/db"
	"events-go/internal/router"
	"events-go/internal/user"

	"github.com/gofiber/fiber/v3"
)


func main(){
	cfg:= config.Load()
	ctx:= context.Background()

	pool, err := db.NewPostgress(ctx, cfg.DBUrl)

	if(err != nil){
		log.Fatalf("db connection failed: %v", err)
	}
	defer pool.Close()


	// wire user domain: repo -> service -> handler
	userRepo := user.NewPostgresRepository(pool)
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	app := fiber.New()
	router.Register(app, userHandler)

	log.Fatal(app.Listen(":" + cfg.Port))
}