package otp

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type OTPServiceConfiguration func(*OTPService) error
type OTPService struct {
	rdb *redis.Client
}

func NewOTPService(cfgs ...OTPServiceConfiguration) (*OTPService, error) {
	os := &OTPService{}
	for _, cfg := range cfgs {
		if err := cfg(os); err != nil {
			return nil, err
		}
	}
	return os, nil
}

func WithRedisClient(rdb *redis.Client) OTPServiceConfiguration {
	return func(o *OTPService) error {
		o.rdb = rdb
		return nil
	}
}

func (s *OTPService) GenerateAndStoreOTP(ctx context.Context, prefix string, identifier string) (string, error) {
	err := s.checkRateLimit(ctx, prefix, identifier)
	if err != nil {
		return "", err
	}
	otp, err := generateRandomSixDigitNumber()
	if err != nil {
		return "", err
	}

	key := prefix + otpKeyPrefix + identifier

	err = s.rdb.SetEx(ctx, key, otp, otpExpirationTime).Err()
	if err != nil {
		slog.Error("failed to store otp in redis", "error", err)
		return "", ErrStoreOTP(err)
	}
	slog.Info("otp was sent the otp was", "otp", otp)
	return otp, nil
}

func (s *OTPService) VerifyOTP(ctx context.Context, prefix, identifier, userOTP string) (bool, error) {
	key := prefix + otpKeyPrefix + identifier

	storedOTP, err := s.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return false, nil
	}

	if err != nil {
		return false, ErrGetOTP(err)
	}

	if storedOTP == userOTP {
		s.rdb.Del(ctx, key)
		return true, nil
	}

	return false, nil
}

func (s *OTPService) checkRateLimit(ctx context.Context, prefix string, identifier string) error {
	key := prefix + rateLimitKeyPrefix + identifier
	now := time.Now()
	windowStart := now.Add(-rateLimitWindow)

	pipe := s.rdb.TxPipeline()

	// remove members where the score is between -inf and windowStart.
	pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart.UnixNano()))

	// 2. Add the timestamp of the current request.

	count := pipe.ZCard(ctx, key)
	pipe.Expire(ctx, key, rateLimitWindow)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return ErrFailedExecPipeLine(err)
	}

	// 5. Check if the count exceeds the limit.
	if count.Val() > maxRequestsPerWindow {
		return ErrRateLimit(err)
	}
	s.rdb.ZAdd(ctx, key, redis.Z{
		Score:  float64(now.UnixNano()),
		Member: float64(now.UnixNano()),
	})

	return nil
}
