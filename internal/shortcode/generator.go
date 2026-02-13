package shortcode

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const codeLen = 10

func Generate() (string, error) {
	out := make([]byte, codeLen)
	for i := 0; i < codeLen; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(63))
		if err != nil {
			return "", fmt.Errorf("rand int: %w", err)
		}

		out[i] = encodeIndex(byte(n.Int64()))
	}
	return string(out), nil
}

func encodeIndex(x byte) byte {
	switch {
	case x < 26:
		return 'a' + x
	case x < 52:
		return 'A' + (x - 26)
	case x < 62:
		return '0' + (x - 52)
	default:
		return '_'
	}
}
