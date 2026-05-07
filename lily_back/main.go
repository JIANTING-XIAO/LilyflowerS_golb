package main

import (
	"log"

	"lily_blog/lily_back/internal/config"
	"lily_blog/lily_back/internal/repository"
	"lily_blog/lily_back/internal/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	db, err := repository.NewDB(cfg.Database)
	if err != nil {
		log.Fatalf("init database failed: %v", err)
	}

	engine := router.New(db, cfg)

	log.Printf("lily_back listening on %s", cfg.Server.Address())
	if err := engine.Run(cfg.Server.Address()); err != nil {
		log.Fatalf("run server failed: %v", err)
	}
}
