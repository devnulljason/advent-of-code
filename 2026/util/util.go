package util

import (
	"bufio"
	"log"
	"os"
)

func HandleErr(err error) {
	if err != nil {
		log.Fatalf("encountered error: %v", err)
	}
}

func ReadAll(path string) []string {
	f, err := os.Open(path)
	HandleErr(err)
	defer func() {
		HandleErr(f.Close())
	}()

	scanner := bufio.NewScanner(f)
	lines := make([]string, 0)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	HandleErr(scanner.Err())

	return lines
}
