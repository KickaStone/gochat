package random

import (
	"crypto/rand"
	"math"
	"math/big"
	"strconv"
	"time"

	"github.com/google/uuid"
)

func GetRandomInt(randLen int) int {
	// Calculate the range: 10^(len-1) to 10^len - 1
	lowerBound := int(math.Pow(10, float64(randLen-1)))
	upperBound := int(math.Pow(10, float64(randLen))) - 1
	rangeSize := upperBound - lowerBound + 1

	// Generate a cryptographically secure random number
	randomBig, err := rand.Int(rand.Reader, big.NewInt(int64(rangeSize)))
	if err != nil {
		// Fallback to time-based seed if crypto/rand fails
		return lowerBound + int(time.Now().UnixNano())%rangeSize
	}

	return lowerBound + int(randomBig.Int64())
}

func GetNowAndLenRandomString(randLen int) string {
	return time.Now().Format("20060102") + strconv.Itoa(GetRandomInt(randLen))
}

func GetUUID() string {
	return uuid.New().String()
}
