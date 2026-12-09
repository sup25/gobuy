package utils

import (
	"log"
	"strconv"
)

func ParseInt(value string) int {
	if value == "" {
		return 0
	}

	i, err := strconv.Atoi(value)
	if err != nil {
		log.Println("strconv.Atoi error:", err)
		return 0
	}

	return i
}
