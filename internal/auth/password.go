package auth

import "golang.org/x/crypto/bcrypt"

type PasswordManager interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type BcryptPasswordManager struct{}

func NewBcryptPasswordManager() PasswordManager {
	return &BcryptPasswordManager{}
}

func (b *BcryptPasswordManager) Hash(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func (b *BcryptPasswordManager) Compare(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
