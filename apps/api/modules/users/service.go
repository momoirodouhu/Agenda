package users

import (
	"context"
	stderrors "errors"
	"strconv"
	"time"

	"github.com/FacileStudio/porte"
	"github.com/FacileStudio/porte/session"
	"github.com/FacileStudio/tronc/errors"
	"github.com/momoirodouhu/Agenda/apps/api/schemas"

	"gorm.io/gorm"
)

// Service implements user profile and API token operations.
type Service struct {
	orm        *gorm.DB
	tokens     Auth
	controller *Controller
}

// Auth is the auth service, narrowed to what this module needs of it.
//
// A named API token is a porte session with a label on it and no expiry, so
// there is no second table and no second branch in the authentication path —
// which is what there used to be, and what made api_tokens a credential store
// porte's middleware would not have known to read.
type Auth interface {
	Issue(ctx context.Context, userID int64, label string) (string, porte.Session, error)
	Sessions() *session.Manager
}

// NewService builds a user service over the given database.
func NewService(orm *gorm.DB, tokens Auth) *Service {
	service := &Service{orm: orm, tokens: tokens}
	service.controller = newController(service)
	return service
}

func (service *Service) getUser(context context.Context, userID string) (*User, error) {
	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		return nil, errors.Internal("failed to parse user id", err)
	}

	var record schemas.User
	if err := service.orm.WithContext(context).Where("id = ?", id).First(&record).Error; err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("user not found")
		}
		return nil, errors.Internal("failed to read user", err)
	}

	return mapUser(record), nil
}

func (service *Service) listUsers(context context.Context) ([]User, error) {
	var records []schemas.User
	if err := service.orm.WithContext(context).Order("name asc, email asc, id asc").Find(&records).Error; err != nil {
		return nil, errors.Internal("failed to list users", err)
	}

	users := make([]User, 0, len(records))
	for _, record := range records {
		users = append(users, *mapUser(record))
	}

	return users, nil
}

// updateUser applies profile and email changes to an account.
func (service *Service) updateUser(context context.Context, userID string, name *string, email *string) (*User, error) {
	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		return nil, errors.Internal("failed to parse user id", err)
	}

	updates := map[string]any{}
	if name != nil {
		updates["name"] = *name
	}
	if email != nil {
		updates["email"] = *email
	}

	result := service.orm.WithContext(context).
		Model(&schemas.User{}).
		Where("id = ?", id).
		Updates(updates)
	if result.Error != nil {
		if stderrors.Is(result.Error, gorm.ErrDuplicatedKey) {
			return nil, errors.Conflict("email already registered")
		}
		return nil, errors.Internal("failed to update user", result.Error)
	}
	var record schemas.User
	if err := service.orm.WithContext(context).Where("id = ?", id).First(&record).Error; err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("user not found")
		}
		return nil, errors.Internal("failed to read user", err)
	}

	return mapUser(record), nil
}

func mapUser(record schemas.User) *User {
	return &User{
		ID:           strconv.FormatInt(record.ID, 10),
		Email:        record.Email,
		Name:         record.Name,
		AvatarURL:    record.Avatar(),
		AvatarSource: record.AvatarOrigin(),
		Locale:       record.Locale,
		CreatedAt:    record.CreatedAt.UTC().Format(time.RFC3339),
	}
}

// createApiToken issues a new labelled API token for the caller.
func (service *Service) createApiToken(ctx context.Context, userID string, name string) (string, *porte.Session, error) {
	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		return "", nil, errors.Internal("failed to parse user id", err)
	}

	rawToken, issued, err := service.tokens.Issue(ctx, id, name)
	if err != nil {
		return "", nil, err
	}
	return rawToken, &issued, nil
}

// listApiTokens returns the caller's labelled sessions.
//
// Only labelled sessions are considered: the unlabelled ones are browser
// logins, and listing those here would show somebody their own laptop as an
// API token and offer to revoke it.
func (service *Service) listApiTokens(ctx context.Context, userID string) ([]porte.Session, error) {
	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		return nil, errors.Internal("failed to parse user id", err)
	}
	sessions, err := service.tokens.Sessions().List(ctx, id)
	if err != nil {
		return nil, errors.Internal("failed to read api tokens", err)
	}
	tokens := make([]porte.Session, 0)
	for _, candidate := range sessions {
		if candidate.Label != "" {
			tokens = append(tokens, candidate)
		}
	}
	return tokens, nil
}

func (service *Service) deleteApiToken(ctx context.Context, userID string, tokenID string) error {
	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		return errors.Internal("failed to parse user id", err)
	}
	sessionID, err := strconv.ParseInt(tokenID, 10, 64)
	if err != nil || sessionID <= 0 {
		return errors.Invalid("invalid api token id")
	}
	manager := service.tokens.Sessions()
	sessions, err := manager.List(ctx, id)
	if err != nil {
		return errors.Internal("failed to read api tokens", err)
	}
	found := false
	for _, candidate := range sessions {
		if candidate.ID == sessionID && candidate.Label != "" {
			found = true
			break
		}
	}
	if !found {
		return errors.NotFound("api token not found")
	}
	if err := manager.Revoke(ctx, id, sessionID); err != nil {
		if stderrors.Is(err, porte.ErrNotFound) {
			return errors.NotFound("api token not found")
		}
		return errors.Internal("failed to revoke the api token", err)
	}
	return nil
}
