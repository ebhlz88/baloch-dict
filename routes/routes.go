package routes

import (
	"encoding/json"
	"net/http"

	"github.com/ebhlz88/baloch-dict/handlers"
	"github.com/gorilla/mux"
)

type router struct {
	router  *mux.Router
	handler *handlers.Handler
}

func NewRouter(handler *handlers.Handler) *router {
	routerr := mux.NewRouter()
	return &router{
		router:  routerr,
		handler: handler,
	}
}

func (r *router) GetRouter() *mux.Router {
	return r.router
}
func (r *router) InitRoutes() error {
	r.router.HandleFunc("/", r.handler.CreateUser).Methods("POST")
	r.router.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "page not found"})
	})
	return nil
}
