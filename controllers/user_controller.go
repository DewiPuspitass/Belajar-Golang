package controllers

import (
	"net/http"

	"github.com/DewPuspitass/belajar-golang/services"
)

type UserController struct {
	userService *services.UserService
}

func NewUserController(userService *services.UserService) *UserController {
	return &UserController{userService: userService}
}

func (c *UserController) Index(w http.ResponseWriter, r *http.Request) {
	c.userService.Index(w, r)
}

func (c *UserController) Create(w http.ResponseWriter, r *http.Request) {
	c.userService.Create(w, r)
}
