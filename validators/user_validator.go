package validators

import (
	"github.com/DewPuspitass/belajar-golang/models"
	"github.com/go-playground/validator/v10"
)

type CreateUserRequest struct {
	Name  string `json:"name" validate:"required,min=3,max=50"`
	Email string `json:"email" validate:"required,email"`
}

var validate = validator.New()

func (request *CreateUserRequest) Validate() error {
	return validate.Struct(request)
}

func (request *CreateUserRequest) ToUserModel() models.User {
	return models.User{
		Name:  request.Name,
		Email: request.Email,
	}
}
