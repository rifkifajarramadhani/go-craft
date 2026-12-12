package jobs

import (
	"context"
	"log/slog"

	appmail "__GO_CRAFT_MODULE__/internal/mail"
	"__GO_CRAFT_MODULE__/internal/user"
)

type WelcomeNotifier struct {
	mailer *appmail.Mailer
	logger *slog.Logger
}

func NewWelcomeNotifier(mailer *appmail.Mailer, logger *slog.Logger) *WelcomeNotifier {
	return &WelcomeNotifier{mailer: mailer, logger: logger}
}

func (n *WelcomeNotifier) NotifyWelcome(ctx context.Context, account user.User) error {
	if _, err := n.mailer.Queue(ctx, appmail.Welcome{
		Username: account.Username,
		Email:    account.Email,
	}, appmail.QueueOptions{}); err != nil {
		n.logger.WarnContext(ctx, "queue welcome email failed", "user_id", account.ID, "error", err)
		return err
	}

	return nil
}
