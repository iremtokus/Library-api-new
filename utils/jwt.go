package utils

import (
    "errors"
    "strings"

    "github.com/golang-jwt/jwt/v4"
)

var jwtKey = []byte("secret_key")

// JWT üretme
func GenerateJWT(userID string) (string, error) {
    claims := jwt.MapClaims{
        "userId": userID, // tutarlılık için "userId" kullandık
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtKey)
}

// JWT doğrulama (middleware ve Me endpointi için)
func ValidateJWT(tokenStr string) (string, error) {
    // "Bearer " prefixini temizle
    tokenStr = strings.TrimSpace(strings.TrimPrefix(tokenStr, "Bearer "))

    token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, errors.New("unexpected signing method")
        }
        return jwtKey, nil
    })

    if err != nil || !token.Valid {
        return "", errors.New("invalid or expired token")
    }

    claims, ok := token.Claims.(jwt.MapClaims)
    if !ok {
        return "", errors.New("invalid claims")
    }

    idStr, ok := claims["userId"].(string)
    if !ok {
        return "", errors.New("userId not found in token")
    }

    return idStr, nil
}


