package utils

import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) { // passing password through arguement
	HashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err // "", string default used when returning twp things have tpp declare type.
	}

	return string(HashPassword), nil
}

func ComparePassword(plainPass, HashedPass string) error {
	err := bcrypt.CompareHashAndPassword([]byte(HashedPass), []byte(plainPass))
	if err != nil {
		return err
	}
	return nil
}