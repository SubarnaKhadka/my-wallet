package helper

import "fmt"

func CustomerAccountCode(baseCode string, userID uint) string {
	return fmt.Sprintf("%s-%06d", baseCode, userID)
}
