package jobs

import (
	"context"
	"log/slog"

	appmail "__GO_CRAFT_MODULE__/internal/mail"
	"__GO_CRAFT_MODULE__/internal/user"
)

type VerificationNotifier struct {
	mailer *appmail.Mailer
	logger *slog.Logger
}

func NewVerificationNotifier(mailer *appmail.Mailer, logger *slog.Logger) *VerificationNotifier {
	return &VerificationNotifier{mailer: mailer, logger: logger}
}

func (n *VerificationNotifier) NotifyVerification(ctx context.Context, account user.User, token string) error {
	if _, err := n.mailer.Queue(ctx, appmail.EmailVerification{
		Username: account.Username,
		Email:    account.Email,
		Token:    token,
	}, appmail.QueueOptions{}); err != nil {
		n.logger.WarnContext(ctx, "queue email verification failed", "user_id", account.ID, "error", err)
		return err
	}

	return nil
}
