package parsing

import (
	"os"
	"strings"
)

func CheckStringPresenceInFile(searchText string, filePath string) (stringExists bool, err error) {
	fileBytes, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	file := string(fileBytes)

	if strings.Contains(file, searchText) {
		stringExists = true
		return
	}

	// Not found
	return
}
