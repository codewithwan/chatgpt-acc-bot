package bot

import (
	"fmt"
	"strings"

	"chatgpt-account-bot/errors"
	"chatgpt-account-bot/utils"

	tele "gopkg.in/telebot.v3"
)

func (ctrl *BotController) SetupHandler(c tele.Context) error {
	created, err := ctrl.accountStore.SetupOwner(c.Sender().ID, c.Sender().Username)
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed running setup"))
	}

	ownerID, exists, err := ctrl.accountStore.GetOwnerID()
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed reading owner status"))
	}

	if created {
		return c.Send(fmt.Sprintf("✅ Setup complete.\nYou are now owner: <code>%d</code>\nUse <code>/add-user id1,id2</code> to grant access.", c.Sender().ID), tele.ModeHTML)
	}

	if exists && ownerID == c.Sender().ID {
		return c.Send("✅ This instance is already setup and you are the owner.", tele.ModeHTML)
	}

	return c.Send(fmt.Sprintf("❌ Setup already locked by owner <code>%d</code>.", ownerID), tele.ModeHTML)
}

func (ctrl *BotController) AddUserHandler(c tele.Context) error {
	if err := ctrl.ensureOwner(c); err != nil {
		return err
	}

	if len(c.Args()) == 0 {
		return ctrl.sendError(c, errors.NewValidationError("Missing user IDs. Use: /add-user 12345,67890"))
	}

	ids, invalid := parseUserIDs(strings.Join(c.Args(), " "))
	if len(ids) == 0 {
		return ctrl.sendError(c, errors.NewValidationError("No valid user IDs found. Example: /add-user 12345,67890"))
	}

	added, skipped, err := ctrl.accountStore.AddAllowedUsers(c.Sender().ID, c.Sender().Username, ids)
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError(err.Error()))
	}

	var b strings.Builder
	b.WriteString("✅ <b>Access list updated</b>\n")
	b.WriteString(fmt.Sprintf("- Added: <b>%d</b>\n", len(added)))
	b.WriteString(fmt.Sprintf("- Already exists: <b>%d</b>\n", len(skipped)))
	if len(invalid) > 0 {
		b.WriteString(fmt.Sprintf("- Invalid ignored: <b>%d</b>\n", len(invalid)))
	}
	if len(added) > 0 {
		b.WriteString(fmt.Sprintf("\nAdded IDs: <code>%s</code>", joinInt64(added)))
	}

	return c.Send(b.String(), tele.ModeHTML)
}

func (ctrl *BotController) RemoveUserHandler(c tele.Context) error {
	if err := ctrl.ensureOwner(c); err != nil {
		return err
	}

	if len(c.Args()) == 0 {
		return ctrl.sendError(c, errors.NewValidationError("Missing user IDs. Use: /remove-user 12345,67890"))
	}

	ids, invalid := parseUserIDs(strings.Join(c.Args(), " "))
	if len(ids) == 0 {
		return ctrl.sendError(c, errors.NewValidationError("No valid user IDs found. Example: /remove-user 12345,67890"))
	}

	removed, skipped, err := ctrl.accountStore.RemoveAllowedUsers(c.Sender().ID, ids)
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError(err.Error()))
	}

	var b strings.Builder
	b.WriteString("✅ <b>Access removal completed</b>\n")
	b.WriteString(fmt.Sprintf("- Removed: <b>%d</b>\n", len(removed)))
	b.WriteString(fmt.Sprintf("- Not removed: <b>%d</b>\n", len(skipped)))
	if len(invalid) > 0 {
		b.WriteString(fmt.Sprintf("- Invalid ignored: <b>%d</b>\n", len(invalid)))
	}
	if len(removed) > 0 {
		b.WriteString(fmt.Sprintf("\nRemoved IDs: <code>%s</code>", joinInt64(removed)))
	}

	return c.Send(b.String(), tele.ModeHTML)
}

func (ctrl *BotController) ListUserHandler(c tele.Context) error {
	if err := ctrl.ensureOwner(c); err != nil {
		return err
	}

	users, err := ctrl.accountStore.ListAllowedUsers(c.Sender().ID)
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError(err.Error()))
	}

	if len(users) == 0 {
		return c.Send("No allowed users configured.", tele.ModeHTML)
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("<b>Allowed Users (%d)</b>\n\n", len(users)))
	for i, user := range users {
		username := user.Username
		if username == "" {
			username = "-"
		}
		b.WriteString(fmt.Sprintf("%d. <code>%d</code> [%s] @%s\n", i+1, user.TelegramUserID, utils.EscapeHTML(user.Role), utils.EscapeHTML(username)))
	}

	return c.Send(b.String(), tele.ModeHTML)
}

func (ctrl *BotController) ensureOwner(c tele.Context) error {
	ownerID, exists, err := ctrl.accountStore.GetOwnerID()
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed reading owner"))
	}
	if !exists {
		return ctrl.sendError(c, errors.NewValidationError("Instance not setup yet. Run /setup first."))
	}
	if ownerID != c.Sender().ID {
		return ctrl.sendError(c, errors.NewProcessError("Only setup owner can run this command."))
	}
	return nil
}
