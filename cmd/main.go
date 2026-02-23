package main

import (
	"fmt"

	"github.com/MLbeL/LinkShortener/internal/auth"
	"github.com/MLbeL/LinkShortener/internal/link"
	"github.com/MLbeL/LinkShortener/internal/user"
	"github.com/MLbeL/LinkShortener/pkg/db"
	"github.com/MLbeL/LinkShortener/pkg/middleware"

	"github.com/MLbeL/LinkShortener/configs"

	"net/http"
)

func main() {
	conf := configs.LoadConfig()
	database := db.NewDb(conf)

	linkrepo := link.NewLinkRepository(database)
	userRepo := user.NewUserRepository(database)

	authService := auth.NewAuthService(userRepo)

	router := http.NewServeMux()
	auth.NewHandlerAuth(router, auth.AuthHandlerDeps{
		Config:      conf,
		AuthService: authService,
	})
	link.NewHandlerLink(router, &link.LinkHandlerDeps{
		LinkRepo: linkrepo,
		Config:   conf,
	})

	stack := middleware.Chain(middleware.CORS, middleware.Logging)
	server := http.Server{
		Addr:    ":8080",
		Handler: stack(router),
	}

	fmt.Println("Server is listening on port 8080")
	server.ListenAndServe()
}
