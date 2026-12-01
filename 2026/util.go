package main

import (
	"bufio"
	"log"
	"os"
)

func handleErr(err error) {
	if err != nil {
		log.Fatalf("encountered error: %v", err)
	}
}

func readAll(path string) []string {
	f, err := os.Open(path)
	handleErr(err)
	defer func() {
		handleErr(f.Close())
	}()

	scanner := bufio.NewScanner(f)
	lines := make([]string, 0)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	handleErr(scanner.Err())

	return lines
}
