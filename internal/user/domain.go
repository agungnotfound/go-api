package user

type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

type Repository interface {
	GetAll() ([]User, error)
	GetByID(id int64) (*User, error)
	Create(user *User) error
}

type UseCase interface {
	GetUsers() ([]User, error)
	GetUserByID(id int64) (*User, error)
	RegisterUser(user *User) error
}
