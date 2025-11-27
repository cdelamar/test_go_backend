package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// GenerateToken crée un JWT signé pour un utilisateur donné.
func GenerateToken(userID int, email string) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", errors.New("JWT_SECRET is not set in environment")
	}

	// Définition des "claims" (les infos contenues dans le token)
	claims := jwt.MapClaims{
		"sub":   userID,                                // Subject (ID de l'utilisateur)
		"email": email,                                 // Email (optionnel, mais pratique)
		"exp":   time.Now().Add(time.Hour * 24).Unix(), // Expiration (24h)
		"iat":   time.Now().Unix(),                     // Issued At (date de création)
	}

	// Création du token avec l'algorithme de signature HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Signature du token avec notre clé secrète
	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}
