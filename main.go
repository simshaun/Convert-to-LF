package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func normalize(data []byte) []byte {
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	data = bytes.ReplaceAll(data, []byte("\r"), []byte("\n"))
	return data
}

func shouldConvert(path string) (bool, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	// skip binary files (simple heuristic)
	if bytes.Contains(data, []byte{0}) {
		return false, nil
	}

	newData := normalize(data)

	return !bytes.Equal(data, newData), nil
}

func convertFile(path string) error {

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	newData := normalize(data)

	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	return os.WriteFile(path, newData, info.Mode())
}

func main() {

	root := "."

	if len(os.Args) > 1 {
		root = os.Args[1]
	}

	var targets []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {

		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		ok, err := shouldConvert(path)

		if err != nil {
			fmt.Fprintf(os.Stderr, "skip: %s (%v)\n", path, err)
			return nil
		}

		if ok {
			targets = append(targets, path)
		}

		return nil
	})

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("\nFiles needing conversion: %d\n\n", len(targets))

	for _, f := range targets {
		fmt.Println(f)
	}

	if len(targets) == 0 {
		fmt.Println("\nNothing to do.")
		return
	}

	fmt.Print("\nProceed? (y/N): ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')

	input = strings.TrimSpace(strings.ToLower(input))

	if input != "y" && input != "yes" {
		fmt.Println("Cancelled.")
		return
	}

	fmt.Println()

	var converted int

	for _, path := range targets {

		err := convertFile(path)

		if err != nil {
			fmt.Fprintf(os.Stderr, "skip: %s (%v)\n", path, err)
			continue
		}

		fmt.Println("converted:", path)
		converted++
	}

	fmt.Printf("\nConverted files: %d\n", converted)
}