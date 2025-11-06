package utils

import (
	"math/rand"
	"time"
)

// GeneratePassword generates a random password based on employee details
func GeneratePassword(params []string, length int, specialChars string) string {
	if length == 0 {
		length = 8
	}
	if specialChars == "" {
		specialChars = "@#$%"
	}

	const (
		lowerChars = "abcdefghijklmnopqrstuvwxyz"
		upperChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		digitChars = "0123456789"
	)

	allChars := lowerChars + upperChars + digitChars + specialChars

	rand.Seed(time.Now().UnixNano())
	password := make([]byte, length)

	// Ensure at least one of each type
	password[0] = lowerChars[rand.Intn(len(lowerChars))]
	password[1] = upperChars[rand.Intn(len(upperChars))]
	password[2] = digitChars[rand.Intn(len(digitChars))]
	password[3] = specialChars[rand.Intn(len(specialChars))]

	// Fill rest randomly
	for i := 4; i < length; i++ {
		password[i] = allChars[rand.Intn(len(allChars))]
	}

	// Shuffle
	rand.Shuffle(len(password), func(i, j int) {
		password[i], password[j] = password[j], password[i]
	})

	return string(password)
}

// ValidateMobileNumber validates mobile number format
func ValidateMobileNumber(mobile string) bool {
	if len(mobile) < 10 || len(mobile) > 10 {
		return false
	}
	for _, char := range mobile {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}
