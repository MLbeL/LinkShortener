package auth

import (
	"log"
	"net/http"

	"github.com/MLbeL/LinkShortener/configs"
	"github.com/MLbeL/LinkShortener/pkg/jwt"
	"github.com/MLbeL/LinkShortener/pkg/request"
	"github.com/MLbeL/LinkShortener/pkg/response"
)

type AuthHandler struct {
	*configs.Config
	*AuthService
}

type AuthHandlerDeps struct {
	*configs.Config
	*AuthService
}

func NewHandlerAuth(router *http.ServeMux, deps AuthHandlerDeps) {
	handler := &AuthHandler{
		Config:      deps.Config,
		AuthService: deps.AuthService,
	}
	router.HandleFunc("POST /auth/login", handler.HandlerAuth())
	router.HandleFunc("POST /auth/register", handler.HandlerRegister())
}

func (au AuthHandler) HandlerAuth() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := request.HandleBody[LoginRequest](&w, r)
		if err != nil {
			return
		}
		email, err := au.AuthService.Login(body.Email, body.Password)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		token, err := jwt.NewJWT(au.Config.Auth.Secret).Create(jwt.JWTData{
			Email: email,
		})
		if err != nil {
			log.Println("error for jwt: ", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := LoginResponse{
			Token: token,
		}
		response.Json(data, w, 200)
	}
}

func (au AuthHandler) HandlerRegister() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Register, err := request.HandleBody[RegisterRequest](&w, r)
		if err != nil {
			log.Println("error:", err.Error())
			return
		}

		email, err := au.AuthService.Register(Register.Email, Register.Password, Register.Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		token, err := jwt.NewJWT(au.Config.Auth.Secret).Create(jwt.JWTData{
			Email: email,
		})
		if err != nil {
			log.Println("error for jwt: ", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := RegisterResponse{
			Token: token,
		}
		response.Json(data, w, 200)

	}
}
