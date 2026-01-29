package httpserver

import (
	"net/http"

	userapi "github.com/Thuya-Myint/user-auth/internal/api/http"
	"github.com/Thuya-Myint/user-auth/internal/api/middleware"
)

type Server struct {
	addr        string
	userHandler *userapi.UserHandler
}

func New(addr string, userHandler *userapi.UserHandler) *Server {
	return &Server{
		addr:        addr,
		userHandler: userHandler,
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	// Apply Middlewares
	var handler http.Handler = mux
	handler = middleware.Logging(handler)
	handler = middleware.Recovery(handler)

	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			s.userHandler.CreateUser(w, r)
		case http.MethodGet:
			s.userHandler.GetUser(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	return http.ListenAndServe(s.addr, handler)
}
