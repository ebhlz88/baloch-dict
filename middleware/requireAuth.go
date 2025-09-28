package middleware

import (
	"fmt"
	"net/http"
	"os"

	"github.com/ebhlz88/baloch-dict/utils"
	"github.com/golang-jwt/jwt/v5"
)

func ValidateJWT(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		// hmacSampleSecret is a []byte containing your secret, e.g. []byte("my_secret_key")
		return []byte(os.Getenv("SECRET")), nil
	})

}

func WithJWTAuth(HandlerFunc http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		_, err := ValidateJWT(authHeader)
		if err != nil {
			utils.WriteJSONResponse(w, http.StatusUnauthorized, utils.APIError{
				Message: "unauthorized",
				Code:    http.StatusUnauthorized,
			})
			return
		}
		fmt.Println("Token is valid")
		HandlerFunc(w, r)
	}
}
