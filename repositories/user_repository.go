package repositories

import (
	"database/sql"
	"math/rand"
	"time"

	"github.com/DewPuspitass/belajar-golang/models"
	"github.com/oklog/ulid/v2"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindAllUsers() ([]models.User, error) {
	data, err := r.db.Query("SELECT * FROM users")
	if err != nil {
		return nil, err
	}

	defer data.Close()

	var users []models.User
	for data.Next() {
		var user models.User
		if err := data.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func (r *UserRepository) SaveUser(user models.User) (models.User, error) {
	entropy := ulid.Monotonic(rand.New(rand.NewSource(time.Now().UnixNano())), 0)
	ms := ulid.Timestamp(time.Now())
	newUlid := ulid.MustNew(ms, entropy)
	user.ID = newUlid.String()

	_, err := r.db.Exec("INSERT INTO users (id, name, email) VALUES (?, ?, ?)", user.ID, user.Name, user.Email)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (r *UserRepository) IsEmailTaken(email string) (bool, error) {
	var existingEmail string

	err := r.db.QueryRow("SELECT email FROM users WHERE email = ?", email).Scan(&existingEmail)
	if err == sql.ErrNoRows {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}
