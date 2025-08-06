package main

import (
	"log"
	"net/http"

	"github.com/DewPuspitass/belajar-golang/controllers"
	"github.com/DewPuspitass/belajar-golang/database"
	"github.com/DewPuspitass/belajar-golang/repositories"
	"github.com/DewPuspitass/belajar-golang/routes"
	"github.com/DewPuspitass/belajar-golang/services"
)

func main() {
	userRepository := repositories.NewUserRepository(database.InitDatabase())
	userservice := services.NewUserService(userRepository)
	userController := controllers.NewUserController(userservice)

	route := routes.SetupRouter(userController)

	if err := http.ListenAndServe(":8080", route); err != nil {
		log.Fatal(err)
	}
}
