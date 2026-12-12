package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"go-api/controller/dto"
	"go-api/model/entity"
	"go-api/repository"
	"go-api/utils"
)

var ErrInvalidRefreshToken = errors.New("invalid refresh token")

type userAuthenService struct {
	authRepo    repository.AuthenticationRepository
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
}

type UserAuthenService interface {
	Login(ctx context.Context, email string, password string) (*entity.User, error)
	AddSession(ctx context.Context, userID int32, refresh_token string, expiresAt time.Time, userAgent string, ipAddress string) error
	Refresh(ctx context.Context, refreshToken string, userAgent string, ipAddress string) (*dto.UserInfo, error)
	Logout(ctx context.Context, refreshToken string) error
}

func NewUserAuthenService(userRepo repository.UserRepository, authRepo repository.AuthenticationRepository, sessionRepo repository.SessionRepository) UserAuthenService {
	return &userAuthenService{
		userRepo:    userRepo,
		authRepo:    authRepo,
		sessionRepo: sessionRepo,
	}
}

func (s *userAuthenService) Login(ctx context.Context, email string, password string) (*entity.User, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	auth, err := s.authRepo.GetAuthenticationByID(ctx, user.UserID)
	if err != nil {
		return nil, err
	}

	if !utils.CheckPasswordHash(password, auth.PasswordHash) {
		return nil, fmt.Errorf("invalid credentials")
	}

	return user, nil
}

func (s *userAuthenService) AddSession(ctx context.Context, userID int32, refresh_token string, expiresAt time.Time, userAgent string, ipAddress string) error {
	return s.sessionRepo.AddSession(ctx, userID, refresh_token, userAgent, ipAddress, expiresAt)
}

func (s *userAuthenService) Refresh(ctx context.Context, refreshToken string, userAgent string, ipAddress string) (*dto.UserInfo, error) {
	secret := []byte(os.Getenv("JWT_REFRESH_SECRET"))
	token, err := utils.ValidateToken(refreshToken, secret)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidRefreshToken
	}
	if typ, _ := claims["type"].(string); typ != "refresh" {
		return nil, ErrInvalidRefreshToken
	}

	userIDStr, _ := claims["user_id"].(string)
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	hash := utils.HashToken(refreshToken)
	var (
		userInfo *dto.UserInfo
		reused   bool
	)

	err = s.sessionRepo.Transaction(ctx, func(tx repository.SessionRepository) error {
		session, err := tx.FindByHashForUpdate(ctx, hash)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvalidRefreshToken
			}
			return err
		}
		if session.UserID != int32(userID) {
			return ErrInvalidRefreshToken
		}
		if time.Now().After(session.ExpiresAt) {
			return ErrInvalidRefreshToken
		}

		if session.RevokedAt != nil {
			if err := tx.RevokeAllByUser(ctx, session.UserID); err != nil {
				return err
			}
			reused = true
			return nil
		}

		if err := tx.Revoke(ctx, session.SessionID); err != nil {
			return err
		}

		access, refresh, refreshExp, err := utils.GenerateTokenPair(userIDStr)
		if err != nil {
			return err
		}

		if err := tx.AddSession(ctx, session.UserID, refresh, userAgent, ipAddress, refreshExp); err != nil {
			return err
		}

		userInfo = &dto.UserInfo{
			UserID:       int(session.UserID),
			JwtToken:     access,
			RefreshToken: refresh,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if reused {
		return nil, ErrInvalidRefreshToken
	}
	return userInfo, nil
}

func (s *userAuthenService) Logout(ctx context.Context, refreshToken string) error {
	hash := utils.HashToken(refreshToken)
	session, err := s.sessionRepo.FindByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	if session.RevokedAt != nil {
		return nil
	}
	return s.sessionRepo.Revoke(ctx, session.SessionID)
}
