package crypto

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// Generate a random number between 0 and max-1
func RandomInteger(max int) (random int, err error) {
	if max <= 0 {
		err = fmt.Errorf("max must be > 0")
		return
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return
	}
	random = int(n.Int64())
	return
}
