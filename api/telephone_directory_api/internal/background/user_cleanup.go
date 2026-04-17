package background

import (
	"context"
	"log/slog"
	"phone_directory_api/internal/service"
	"time"
)

type UserCleanupService struct {
	userService *service.UserService
	log         *slog.Logger
	interval    time.Duration
	stopChan    chan struct{}
}

func NewUserCleanupService(
	userService *service.UserService,
	log *slog.Logger,
	interval time.Duration,
) *UserCleanupService {
	return &UserCleanupService{
		userService: userService,
		log:         log,
		interval:    interval,
		stopChan:    make(chan struct{}),
	}
}

func (s *UserCleanupService) Start(ctx context.Context) {
	s.log.Info("Starting user cleanup service",
		slog.Duration("interval", s.interval))

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	s.runCleanup(ctx)

	for {
		select {
		case <-ticker.C:
			s.runCleanup(ctx)
		case <-s.stopChan:
			s.log.Info("Stopping user cleanup service")
			return
		case <-ctx.Done():
			s.log.Info("User cleanup service stopped by context")
			return
		}
	}
}

func (s *UserCleanupService) runCleanup(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	count, err := s.userService.DeactivateExpiredUsers(ctx)
	if err != nil {
		s.log.Error("Failed to deactivate expired users", slog.Any("error", err))
		return
	}

	if count > 0 {
		s.log.Info("Deactivated expired users", slog.Int64("count", count))
	}
}

func (s *UserCleanupService) Stop() {
	close(s.stopChan)
}
