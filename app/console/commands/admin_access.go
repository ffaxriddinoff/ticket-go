package commands

import (
	"fmt"
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"
	"strconv"
	"ticket-backend/app/facades"
	"ticket-backend/app/models"
)

type AdminAccess struct{ Revoke bool }

func (r *AdminAccess) Signature() string {
	if r.Revoke {
		return "admin:revoke"
	}
	return "admin:grant"
}
func (r *AdminAccess) Description() string {
	return "Grant or revoke administrator access for an existing Telegram user"
}
func (r *AdminAccess) Extend() command.Extend { return command.Extend{Category: "admin"} }
func (r *AdminAccess) Handle(ctx console.Context) error {
	id, err := strconv.ParseInt(ctx.Argument(0), 10, 64)
	if err != nil || id <= 0 || len(ctx.Arguments()) != 1 {
		return fmt.Errorf("foydalanish: artisan %s TELEGRAM_ID", r.Signature())
	}
	var user models.User
	if err := facades.Orm().WithContext(ctx).Query().Where("telegram_id", id).First(&user); err != nil {
		return err
	}
	if user.ID == 0 {
		return fmt.Errorf("foydalanuvchi topilmadi; avval Mini App orqali kiring")
	}
	if _, err := facades.Orm().WithContext(ctx).Query().Model(&models.User{}).Where("id", user.ID).Update("is_admin", !r.Revoke); err != nil {
		return err
	}
	facades.Log().Infof("admin access changed via console: user_id=%d is_admin=%t", user.ID, !r.Revoke)
	ctx.Success(fmt.Sprintf("%s (Telegram ID: %d): is_admin=%t", user.DisplayName, id, !r.Revoke))
	return nil
}
