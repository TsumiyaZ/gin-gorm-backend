package utils

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type SessionChecker func(ctx context.Context, sessionKey string) (bool, error)

func AuthMiddleware(public []string, checkSession SessionChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, path := range public {
			if c.Request.URL.Path == path {
				c.Next()
				return
			}
		}

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
			return
		}
		tokenString := parts[1]

		jwtSecret := []byte(os.Getenv("JWT_SECRET"))
		token, err := ValidateToken(tokenString, jwtSecret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}
		log.Println("Parsed Claims:", token.Claims)

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}
		if typ, _ := claims["type"].(string); typ != "access" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token type"})
			return
		}

		sessionKey, _ := claims["sid"].(string)
		if sessionKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		active, err := checkSession(c.Request.Context(), sessionKey)
		if err != nil || !active {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session revoked or expired"})
			return
		}

		c.Set("user_id", claims["user_id"])
		log.Println("Authenticated user ID:", fmt.Sprintf("%v", claims["user_id"]))

		c.Next()
	}
}

func GenerateTokenPair(userID string) (string, string, time.Time, error) {
	log.Println("Generating token pair...")

	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	jwtRefreshSecret := []byte(os.Getenv("JWT_REFRESH_SECRET"))
	jwtExpHrs, err := strconv.Atoi(os.Getenv("JWT_EXPIRATION_HOURS"))
	if err != nil {
		log.Println("Invalid JWT_EXPIRATION_HOURS, using default 1 hour")
		jwtExpHrs = 1
	}

	refreshDays, err := strconv.Atoi(os.Getenv("JWT_REFRESH_EXPIRATION_DAYS"))
	if err != nil || refreshDays <= 0 {
		log.Println("Invalid JWT_REFRESH_EXPIRATION_DAYS, using default 30 days")
		refreshDays = 30
	}
	refreshExp := time.Now().Add(time.Duration(refreshDays) * 24 * time.Hour)

	accessJTI := uuid.NewString()
	refreshJTI := uuid.NewString()

	rtClaims := jwt.MapClaims{
		"user_id": userID,
		"type":    "refresh",
		"jti":     refreshJTI,
		"exp":     refreshExp.Unix(),
	}
	rt := jwt.NewWithClaims(jwt.SigningMethodHS256, rtClaims)
	refreshToken, err := rt.SignedString(jwtRefreshSecret)
	if err != nil {
		return "", "", time.Time{}, err
	}

	atClaims := jwt.MapClaims{
		"user_id": userID,
		"type":    "access",
		"sid":     HashToken(refreshToken),
		"jti":     accessJTI,
		"exp":     time.Now().Add(time.Duration(jwtExpHrs) * time.Hour).Unix(),
	}
	at := jwt.NewWithClaims(jwt.SigningMethodHS256, atClaims)
	accessToken, err := at.SignedString(jwtSecret)
	if err != nil {
		return "", "", time.Time{}, err
	}

	return accessToken, refreshToken, refreshExp, nil
}

func ValidateToken(tokenString string, secret []byte) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secret, nil
	})
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
