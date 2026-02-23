package user

import (
	"github.com/MLbeL/LinkShortener/pkg/db"
)

type UserRepository struct {
	DataBase *db.Db
}

type UserRepositoryDeps struct {
	DataBase *db.Db
}

func NewUserRepository(database *db.Db) *UserRepository {
	return &UserRepository{
		DataBase: database,
	}
}

func (ur *UserRepository) Create(user *User) (*User, error) {
	res := ur.DataBase.DB.Create(user)
	if res.Error != nil {
		return nil, res.Error
	}
	return user, nil
}

func (ur *UserRepository) FindByEmail(email string) (*User, error) {
	var user *User
	res := ur.DataBase.DB.First(&user, "email=?", email)
	if res.Error != nil {
		return nil, res.Error
	}
	return user, nil
}
