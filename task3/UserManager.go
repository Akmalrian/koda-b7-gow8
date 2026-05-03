package task3

import (
	"errors"
	"fmt"
)

type User struct {
	ID   int
	Nama string
}

type UserManager struct {
	Users map[int]*User
}

func (um *UserManager) AddUser(u User) error {
	if _, exists := um.Users[u.ID]; exists {
		return fmt.Errorf("error: user dengan ID %d sudah terdaftar", u.ID)
	}
	um.Users[u.ID] = &u
	fmt.Printf("User %s (ID: %d) berhasil ditambahkan.\n", u.Nama, u.ID)
	return nil
}

func (um *UserManager) GetUser(id int) (*User, error) {
	user, exists := um.Users[id]
	if !exists {
		return nil, errors.New("error: user tidak ditemukan")
	}
	return user, nil
}
