package auth

import "golang.org/x/crypto/bcrypt"

func HashPassword(text string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(text), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}
func ValidatePassword(EnteredPassword string, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(password), []byte(EnteredPassword))
}
