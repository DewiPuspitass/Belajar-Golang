package services

import (
	"encoding/json"
	"net/http"

	"github.com/DewPuspitass/belajar-golang/exceptions"
	"github.com/DewPuspitass/belajar-golang/repositories"
	"github.com/DewPuspitass/belajar-golang/validators"
)

type UserService struct {
	userRepository *repositories.UserRepository
}

func NewUserService(userRepository *repositories.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (s *UserService) Index(w http.ResponseWriter, r *http.Request) {
	users, err := s.userRepository.FindAllUsers()
	if err != nil {
		exceptions.ServiceException(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(users)
}

func (s *UserService) Create(w http.ResponseWriter, r *http.Request) {
	var req validators.CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		exceptions.ServiceException(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		exceptions.HandleValidationErrors(w, err)
		return
	}

	userExists, err := s.userRepository.IsEmailTaken(req.Email)
	if err != nil {
		exceptions.ServiceException(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if userExists {
		exceptions.ServiceException(w, "Email is already registered", http.StatusBadRequest)
		return
	}

	newUser := req.ToUserModel()
	createdUser, err := s.userRepository.SaveUser(newUser)
	if err != nil {
		exceptions.ServiceException(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdUser)
}
