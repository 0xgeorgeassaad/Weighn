package auth

import "github.com/alexedwards/argon2id"

func HashPassword(password string) (string, error) {
	hashePsswd, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hashePsswd, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, hash)
}
