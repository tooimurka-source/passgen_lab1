package generator

import (
	"crypto/rand"
	"errors"
	"math/big"
)

type Options struct {
	Lowercase bool
	Uppercase bool
	Digits    bool
	Specials  bool
}

func Generate(length int, opts Options) (string, error) {
	if length < 1 {
		return "", errors.New("length must be > 0")
	}
	lowercase := "abcdefghijklmnopqrstuvwxyz"
	uppercase := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits := "0123456789"
	specials := "!@#$%^&*()-_=+[]{}<>?/|"

	pool := ""
	if opts.Lowercase {
		pool += lowercase
	}
	if opts.Uppercase {
		pool += uppercase
	}
	if opts.Digits {
		pool += digits
	}
	if opts.Specials {
		pool += specials
	}

	if len(pool) == 0 {
		return "", errors.New("no character categories selected")
	}

	chars := []rune{}
	for i := 0; i < length; i++ {
		idxBig, _ := rand.Int(rand.Reader, big.NewInt(int64(len(pool))))
		chars = append(chars, rune(pool[idxBig.Int64()]))
	}

	return string(chars), nil
}
