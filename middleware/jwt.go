package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"//use version 5
)

var secret = []byte("futureTech")

// first func sign and claim first step for token.
func GenerateJWT(userID string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userID": userID,//use userID as one of the claims
		"exp":    time.Now().Add(time.Hour * 24).Unix(),// use time as a claim e.g. log out if inactive
	})

	tokenString, err := token.SignedString(secret)
	if err != nil {
		return "", err // error handling for wrong signing
	}

	return tokenString, nil
}

func VerifyJWT(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return secret, nil
	})
	if err != nil {
		return nil, err
	}

	return token, nil

}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")//contains token and error
		if authHeader == "" {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}
		// "Bearer eyjjbcjbdcjbdkj.cbkjBCJKBCKJEBFF.6G7347ED87GHE8DFU"

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")// use to remove bearer and space.

		_, err := VerifyJWT(tokenString)//_ used instead oftoken as it has already been verified
		if err != nil {
			http.Error(w, "invalid token", http.StatusInternalServerError)
			return
		}
		next.ServeHTTP(w, r)// collects response writer and response request

		// route has to go through middleware to verify token.

	})
}

