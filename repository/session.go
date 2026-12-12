package repository

import (
	"context"
	"time"

	"go-api/model/entity"
	"go-api/model/query"
	"go-api/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type sessionRepository struct {
	q *query.Query
}

type SessionRepository interface {
	Transaction(ctx context.Context, fc func(tx SessionRepository) error) error
	AddSession(ctx context.Context, userID int32, refreshToken string, userAgent string, ipAddress string, expiresAt time.Time) error
	FindByHash(ctx context.Context, hash string) (*entity.Session, error)
	FindByHashForUpdate(ctx context.Context, hash string) (*entity.Session, error)
	IsActive(ctx context.Context, hash string) (bool, error)
	Revoke(ctx context.Context, sessionID int32) error
	RevokeAllByUser(ctx context.Context, userID int32) error
}

func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &sessionRepository{
		q: query.Use(db),
	}
}

func (s *sessionRepository) Transaction(ctx context.Context, fc func(tx SessionRepository) error) error {
	return s.q.Transaction(func(tx *query.Query) error {
		return fc(&sessionRepository{q: tx})
	})
}

func (s *sessionRepository) AddSession(
	ctx context.Context,
	userID int32,
	refreshToken string,
	userAgent string,
	ipAddress string,
	expiresAt time.Time,
) error {
	session := &entity.Session{
		UserID:           userID,
		RefreshTokenHash: utils.HashToken(refreshToken),
		ExpiresAt:        expiresAt,
	}

	if userAgent != "" {
		session.UserAgent = &userAgent
	}
	if ipAddress != "" {
		session.IPAddress = &ipAddress
	}

	return s.q.Session.WithContext(ctx).Create(session)
}

func (s *sessionRepository) FindByHash(ctx context.Context, hash string) (*entity.Session, error) {
	return s.findByHash(ctx, hash, false)
}

func (s *sessionRepository) FindByHashForUpdate(ctx context.Context, hash string) (*entity.Session, error) {
	return s.findByHash(ctx, hash, true)
}

func (s *sessionRepository) findByHash(ctx context.Context, hash string, forUpdate bool) (*entity.Session, error) {
	q := s.q.Session
	do := q.WithContext(ctx).Where(q.RefreshTokenHash.Eq(hash))
	if forUpdate {
		do = do.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	return do.First()
}

func (s *sessionRepository) IsActive(ctx context.Context, hash string) (bool, error) {
	q := s.q.Session
	count, err := q.WithContext(ctx).
		Where(
			q.RefreshTokenHash.Eq(hash),
			q.RevokedAt.IsNull(),
			q.ExpiresAt.Gt(time.Now().UTC()),
		).
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *sessionRepository) Revoke(ctx context.Context, sessionID int32) error {
	q := s.q.Session
	now := time.Now().UTC()
	_, err := q.WithContext(ctx).
		Where(q.SessionID.Eq(sessionID)).
		UpdateSimple(
			q.RevokedAt.Value(now),
			q.UpdatedAt.Value(now),
		)
	return err
}

func (s *sessionRepository) RevokeAllByUser(ctx context.Context, userID int32) error {
	q := s.q.Session
	now := time.Now().UTC()
	_, err := q.WithContext(ctx).
		Where(q.UserID.Eq(userID), q.RevokedAt.IsNull()).
		UpdateSimple(
			q.RevokedAt.Value(now),
			q.UpdatedAt.Value(now),
		)
	return err
}
