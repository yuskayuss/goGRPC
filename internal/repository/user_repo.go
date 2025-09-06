package repository

import (
	"context"
	"errors"
)

// UserRepository mendefinisikan kontrak (interface) untuk interaksi data user.
// Setiap implementasi repository harus memenuhi kontrak ini.
type UserRepository interface {
	CreateUser(ctx context.Context, username, password string) error
	GetUserPassword(ctx context.Context, username string) (string, error)
}

// In-memory "database" untuk menyimpan data user.
var users = make(map[string]string)

// userRepository adalah implementasi konkret dari UserRepository interface.
// Nama struct-nya diawali huruf kecil, menandakan bahwa ia tidak diekspor.
type userRepository struct{}

// NewUserRepository adalah fungsi konstruktor yang mengembalikan instance
// baru dari implementasi repository. Ia mengembalikan tipe interface, bukan
// tipe konkret, untuk mendukung Dependency Injection.
func NewUserRepository() UserRepository {
	return &userRepository{}
}

// CreateUser menambahkan user baru ke "database" in-memory.
func (r *userRepository) CreateUser(ctx context.Context, username, password string) error {
	if _, ok := users[username]; ok {
		return errors.New("username already exists")
	}
	users[username] = password
	return nil
}

// GetUserPassword mengambil password dari "database" in-memory.
func (r *userRepository) GetUserPassword(ctx context.Context, username string) (string, error) {
	password, ok := users[username]
	if !ok {
		return "", errors.New("user not found")
	}
	return password, nil
}