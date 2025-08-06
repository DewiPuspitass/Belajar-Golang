package routes

import (
	"net/http"

	"github.com/DewPuspitass/belajar-golang/controllers"
)

func SetupRouter(
	userController *controllers.UserController,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /users", userController.Index)
	mux.HandleFunc("POST /users", userController.Create)

	return mux
}
