package routes

import (
	"encoding/json"
	"net/http"

	"github.com/ebhlz88/baloch-dict/handlers"
	"github.com/ebhlz88/baloch-dict/middleware"
	"github.com/gorilla/mux"
)

type router struct {
	router      *mux.Router
	userHandler *handlers.UserHandler
}

func NewRouter(userHandler *handlers.UserHandler) *router {
	routerr := mux.NewRouter()
	return &router{
		router:      routerr,
		userHandler: userHandler,
	}
}

func (r *router) GetRouter() *mux.Router {
	return r.router
}
func (r *router) InitRoutes() error {
	userRoutes := r.router.PathPrefix("/user").Subrouter()
	userRoutes.HandleFunc("/register", r.userHandler.CreateUser).Methods("POST")
	userRoutes.HandleFunc("/login", r.userHandler.LoginUser).Methods("POST")
	userRoutes.HandleFunc("/profile", middleware.WithJWTAuth(r.userHandler.GetUserProfile)).Methods("GET")
	r.router.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "page not found"})
	})
	return nil
}
