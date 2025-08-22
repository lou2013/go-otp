package otp

import (
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
)

func generateRandomSixDigitNumber() (string, error) {
	max := big.NewInt(999999)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		slog.Error("failed to generate random number", "error", err)
		return "", ErrGenerateOTP(err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
