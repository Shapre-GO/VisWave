package helpers

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"time"
)

func GenerateHexTokenOld(orgID int64) string {
	bytes := make([]byte, 50)
	for i := range bytes {
		// В старом пакете функция называется Intn()
		bytes[i] = byte(rand.Intn(256))
	}

	randomStr := hex.EncodeToString(bytes)
	timestamp := time.Now().UnixNano()

	return fmt.Sprintf("%d-%d-%s", orgID, timestamp, randomStr)
}
