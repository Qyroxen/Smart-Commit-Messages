package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: commit-msg <diff-file>")
		return
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	diff := string(data)
	additions := strings.Count(diff, "+")
	deletions := strings.Count(diff, "-")
	files := strings.Count(diff, "diff --git")
	hasTest := strings.Contains(diff, "_test.go") || strings.Contains(diff, "test_")
	hasDoc := strings.Contains(diff, "README") || strings.Contains(diff, ".md")
	fmt.Println("Commit Message Generator")
	fmt.Println("=======================")
	fmt.Printf("Changes: +%d -%d across %d files\n", additions, deletions, files)
	if hasTest {
		fmt.Println("Includes test changes")
	}
	if hasDoc {
		fmt.Println("Includes documentation")
	}
	if additions > deletions*3 {
		fmt.Println("\nSuggested: feat: add new functionality")
	} else if deletions > additions*3 {
		fmt.Println("\nSuggested: refactor: remove unused code")
	} else if hasTest {
		fmt.Println("\nSuggested: test: add/update test cases")
	} else {
		fmt.Println("\nSuggested: fix: update existing implementation")
	}
}