package main

import (
	"github.com/MLbeL/LinkShortener/configs"
	"github.com/MLbeL/LinkShortener/internal/link"
	"github.com/MLbeL/LinkShortener/internal/user"
	"github.com/MLbeL/LinkShortener/pkg/db"
)

func main() {
	conf := configs.LoadConfig()
	db := db.NewDb(conf)
	db.AutoMigrate(link.Link{}, &user.User{})
}
