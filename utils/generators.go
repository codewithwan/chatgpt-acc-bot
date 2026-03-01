package utils

import (
	"crypto/rand"
	"math/big"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v6"
)

type Birthday struct {
	Year  int
	Month int
	Day   int
}

func RandStr(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	var sb strings.Builder
	for i := 0; i < length; i++ {
		idx, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		sb.WriteByte(chars[idx.Int64()])
	}
	return sb.String()
}

func GenerateRandomName() string {
	firstName := strings.ReplaceAll(strings.ReplaceAll(gofakeit.FirstName(), `"`, ""), `'`, "")
	lastName := strings.ReplaceAll(strings.ReplaceAll(gofakeit.LastName(), `"`, ""), `'`, "")

	return firstName + " " + lastName
}

func GenerateRandomBirthday() Birthday {
	today := time.Now()
	minYear := today.Year() - 65
	maxYear := today.Year() - 18

	yearRange := big.NewInt(int64(maxYear - minYear + 1))
	diffYear, _ := rand.Int(rand.Reader, yearRange)
	year := int(diffYear.Int64()) + minYear

	monthRand, _ := rand.Int(rand.Reader, big.NewInt(12))
	month := int(monthRand.Int64()) + 1

	var maxDay int
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		maxDay = 31
	case 4, 6, 9, 11:
		maxDay = 30
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			maxDay = 29
		} else {
			maxDay = 28
		}
	}

	dayRand, _ := rand.Int(rand.Reader, big.NewInt(int64(maxDay)))
	day := int(dayRand.Int64()) + 1

	return Birthday{
		Year:  year,
		Month: month,
		Day:   day,
	}
}
