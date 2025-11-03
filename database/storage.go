package database

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

const DatabaseFile = "database.txt"
const Separator = "::"

var LineBreak = func() string {
	if runtime.GOOS == "windows" {
		return "\r\n"
	}
	return "\n"
}()

type Record struct {
	ID          string
	Title       string
	Description string
}

func SaveRecords(records []Record) error {
	var lines []string
	for _, record := range records {
		line := fmt.Sprint(record.ID, Separator, record.Title, Separator, record.Description)
		lines = append(lines, line)
	}
	content := strings.Join(lines, LineBreak)
	return os.WriteFile(DatabaseFile, []byte(content), 0644)
}

func LoadRecords() ([]Record, error) {
	data, err := os.ReadFile(DatabaseFile)
	if err != nil {

		if os.IsNotExist(err) {
			return []Record{}, nil
		}
		return nil, err
	}

	content := string(data)
	if strings.TrimSpace(content) == "" {
		return []Record{}, nil
	}

	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")

	lines := strings.Split(content, "\n")
	var records []Record

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.Split(line, Separator)
		if len(parts) != 3 {
			continue
		}

		record := Record{
			ID:          parts[0],
			Title:       parts[1],
			Description: parts[2],
		}
		records = append(records, record)
	}

	return records, nil
}
