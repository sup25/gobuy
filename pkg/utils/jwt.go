package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"

	userModels "github.com/sup25/gobuy/internal/user/models"
)

var (
	accessTokenSecret  = []byte(os.Getenv("SECRET_KEY"))
	refreshTokenExpiry = time.Hour * 24 * 7 // 7 days
	accessTokenExpiry  = time.Minute * 15
)

// Return refresh token and its expiry time
func GenerateAuthTokens(user userModels.User) (string, string, time.Time, error) {

	// ---------- ACCESS TOKEN ----------
	accessClaims := jwt.MapClaims{
		"sub":   user.ID.Hex(),
		"email": user.Email,
		"name":  user.Name,
		"role":  user.Role,
		"exp":   time.Now().Add(accessTokenExpiry).Unix(),
		"iat":   time.Now().Unix(),
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)

	signedAccessToken, err := accessToken.SignedString(accessTokenSecret)
	if err != nil {
		return "", "", time.Time{}, err
	}

	// ---------- REFRESH TOKEN ----------
	refreshToken, err := GenerateSecureRandomToken(32)
	if err != nil {
		return "", "", time.Time{}, err
	}

	// Calculate expiry time for the refresh token
	refreshExpiry := time.Now().Add(refreshTokenExpiry)

	return signedAccessToken, refreshToken, refreshExpiry, nil
}

func GenerateSecureRandomToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func ParseGoogleIDToken(idToken string) (*userModels.GoogleClaims, error) {
	token, _, err := jwt.NewParser().ParseUnverified(idToken, &userModels.GoogleClaims{})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*userModels.GoogleClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

func ParseJWT(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return accessTokenSecret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}
