package user

type userUseCase struct {
	repo Repository
}

func NewUserUseCase(r Repository) UseCase {
	return &userUseCase{repo: r}
}

func (u *userUseCase) GetUsers() ([]User, error) {
	return u.repo.GetAll()
}

func (u *userUseCase) GetUserByID(id int64) (*User, error) {
	return u.repo.GetByID(id)
}
