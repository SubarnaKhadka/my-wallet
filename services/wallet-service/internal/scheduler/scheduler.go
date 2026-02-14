// To improve this, will use "github.com/robfig/cron/v3" and redis disturbuted lock
// "github.com/redis/go-redis/v9"

package scheduler

import (
	"context"
	"log"
	"my-wallet/services/wallet-service/internal/dto"
	"my-wallet/services/wallet-service/internal/model"
	"my-wallet/services/wallet-service/internal/repository"
	"my-wallet/services/wallet-service/internal/service"
	"time"
)

type HoldExpirySchedular struct {
	walletHoldRepo repository.WalletHoldRepository
	walletService  service.WalletService
	interval       time.Duration
}

func NewHoldExpirySchedular(
	walletHoldRepo repository.WalletHoldRepository,
	walletService service.WalletService,
	interval time.Duration,
) *HoldExpirySchedular {
	return &HoldExpirySchedular{
		walletHoldRepo: walletHoldRepo,
		walletService:  walletService,
		interval:       interval,
	}
}

func (s *HoldExpirySchedular) expireOldHolds() {
	now := time.Now()
	ctx := context.Background()

	holds, err := s.walletHoldRepo.FindByStatusAndExpiresAtBefore(
		ctx,
		model.ActiveWalletHold,
		now,
	)
	if err != nil {
		log.Println(" Failed to fetch expired holds:", err)
		return
	}

	for _, hold := range holds {
		ref := hold.HoldReference
		if _, err := s.walletService.Release(ctx, dto.ReleaseRequest{
			HoldReference: ref,
		}); err != nil {
			log.Printf("Failed to release expired hold %s: %v\n", ref, err)
			continue
		}
		log.Printf("Expired hold released: %s\n", ref)
	}

}

func (s *HoldExpirySchedular) Start(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.expireOldHolds()
		case <-ctx.Done():
			return
		}
	}
}
