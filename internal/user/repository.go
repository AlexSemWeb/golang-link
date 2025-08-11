package user

import "gotest/pkg/database"

type UserRepository struct {
	Database *database.Database
}

func NewUserRepository(db *database.Database) *UserRepository {
	return &UserRepository{
		db,
	}
}

func (repo *UserRepository) Create(user *User) (*User, error) {
	result := repo.Database.DB.Create(user)

	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (repo *UserRepository) FindByEmail(email string) (*User, error) {
	var user User

	result := repo.Database.DB.First(&user, "email = ?", email)

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil

}
