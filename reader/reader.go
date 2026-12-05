package reader

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func Read(fileLocation string) ([]string, error) {
	currentPath, errPath := os.Getwd()
	if errPath != nil {
		log.Fatal("Failed to get current working directory")
	}
	FilePath := fmt.Sprintf("%s/%s/input", currentPath, fileLocation)
	content, err := os.ReadFile(FilePath)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(content), "\n"), nil
}

func Int64ToStr(number int64) string {
	return strconv.FormatInt(number, 10)
}

func StrToInt64(number string) int64 {
	intVal, _ := strconv.ParseInt(number, 10, 64)
	return intVal
}
