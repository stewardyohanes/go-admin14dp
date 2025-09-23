package utils

import (
	"regexp"
	"strconv"
)

func ValidateEmail(email string) bool {
    emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
    return emailRegex.MatchString(email)
}

func ValidatePositiveInt(value string) (int, bool) {
    num, err := strconv.Atoi(value)
    return num, err == nil && num > 0
}

func ValidatePositiveFloat(value string) (float64, bool) {
    num, err := strconv.ParseFloat(value, 64)
    return num, err == nil && num >= 0
}