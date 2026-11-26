package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"ticket-backend/app/facades"
	"ticket-backend/app/integrations/eticket"
	"ticket-backend/app/models"
	"time"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/support/carbon"
)

var (
	ErrEticketStorageUnavailable = errors.New("eticket secure storage is unavailable")
	ErrEticketNotConnected       = errors.New("eticket account is not connected")
	ErrEticketSessionExpired     = errors.New("eticket session has expired")
)

type EticketAccountService struct {
	client *eticket.AuthClient
}

func NewEticketAccountService() *EticketAccountService {
	return &EticketAccountService{client: eticket.NewAuthClient()}
}

func (*EticketAccountService) Find(ctx context.Context, userID uint) (*models.EticketAccount, error) {
	var account models.EticketAccount
	// Status never needs to read encrypted tokens into a controller.
	err := facades.Orm().WithContext(ctx).Query().
		Select("id", "user_id", "login_hint", "token_expires_at", "refresh_expires_at", "created_at", "updated_at").
		Where("user_id", userID).First(&account)
	if err != nil || account.ID == 0 {
		return nil, err
	}
	return &account, nil
}

func (s *EticketAccountService) Connect(ctx context.Context, userID uint, input eticket.LoginDto) (*models.EticketAccount, error) {
	crypt := facades.Crypt()
	if crypt == nil {
		return nil, ErrEticketStorageUnavailable
	}
	var account models.EticketAccount
	err := facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		// Serialize reconnect/disconnect for one owner, including the login attempt.
		var user models.User
		if err := tx.Where("id", userID).LockForUpdate().FirstOrFail(&user); err != nil {
			return err
		}
		session, err := s.client.Login(ctx, input)
		if err != nil {
			return err
		}
		session.OwnerID = userID
		payload, err := json.Marshal(session)
		if err != nil {
			return ErrEticketStorageUnavailable
		}
		defer clear(payload)
		encrypted, err := crypt.EncryptString(string(payload))
		if err != nil {
			return ErrEticketStorageUnavailable
		}
		if err := tx.Where("user_id", userID).First(&account); err != nil {
			return err
		}
		account.UserID = userID
		account.LoginHint = maskedEticketLogin(input.Username)
		account.EncryptedSession = encrypted
		account.TokenExpiresAt = carbon.NewDateTime(carbon.New(session.TokenExpiresAt))
		account.RefreshExpiresAt = carbon.NewDateTime(carbon.New(session.RefreshExpiresAt))
		if account.ID == 0 {
			return tx.Create(&account)
		}
		return tx.Save(&account)
	})
	if err != nil {
		return nil, err
	}
	account.EncryptedSession = ""
	return &account, nil
}

func (*EticketAccountService) Disconnect(ctx context.Context, userID uint) error {
	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		var user models.User
		if err := tx.Where("id", userID).LockForUpdate().FirstOrFail(&user); err != nil {
			return err
		}
		_, err := tx.Where("user_id", userID).Delete(&models.EticketAccount{})
		return err
	})
}

// AccessToken is for future passenger/ticket clients, never an HTTP resource.
// Refresh is intentionally not guessed: an expired session requires reconnecting.
func (*EticketAccountService) AccessToken(ctx context.Context, userID uint) (string, error) {
	var account models.EticketAccount
	if err := facades.Orm().WithContext(ctx).Query().Where("user_id", userID).First(&account); err != nil {
		return "", err
	}
	if account.ID == 0 {
		return "", ErrEticketNotConnected
	}
	crypt := facades.Crypt()
	if crypt == nil {
		return "", ErrEticketStorageUnavailable
	}
	plaintext, err := crypt.DecryptString(account.EncryptedSession)
	if err != nil {
		return "", ErrEticketStorageUnavailable
	}
	var session eticket.SessionDto
	if json.Unmarshal([]byte(plaintext), &session) != nil || session.OwnerID != userID || session.Token == "" {
		return "", ErrEticketStorageUnavailable
	}
	if !session.TokenExpiresAt.After(time.Now().Add(30 * time.Second)) {
		return "", ErrEticketSessionExpired
	}
	return session.Token, nil
}

func maskedEticketLogin(username string) string {
	if name, domain, ok := strings.Cut(username, "@"); ok {
		runes := []rune(name)
		if len(runes) < 2 {
			return "*@" + domain
		}
		return string(runes[:1]) + strings.Repeat("*", min(3, len(runes)-1)) + "@" + domain
	}
	runes := []rune(username)
	if len(runes) > 4 {
		return "••• " + string(runes[len(runes)-4:])
	}
	return "•••"
}
