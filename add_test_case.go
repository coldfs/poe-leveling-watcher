package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run add_test_case.go \"<log line>\" \"<expected location>\"")
		fmt.Println("Example: go run add_test_case.go \"2025/10/24 13:45:27 [INFO Client] : You have entered The Coast.\" \"The Coast\"")
		os.Exit(1)
	}

	logLine := os.Args[1]
	expectedLocation := os.Args[2]

	// Тестируем с текущим регулярным выражением
	locationRegex := regexp.MustCompile(`You have entered (.+)\.`)
	
	fmt.Printf("Testing new case:\n")
	fmt.Printf("Input: %s\n", logLine)
	fmt.Printf("Expected: %s\n", expectedLocation)
	
	matches := locationRegex.FindStringSubmatch(logLine)
	if len(matches) >= 2 {
		location := strings.TrimSpace(matches[1])
		fmt.Printf("Actual: %s\n", location)
		
		if location == expectedLocation {
			fmt.Printf("✅ PASS - Test case is working correctly\n")
			
			// Генерируем код для добавления в тест
			fmt.Printf("\nTo add this to monitor_test.go, add this test case:\n")
			fmt.Printf("{\n")
			fmt.Printf("    name:        \"%s\",\n", generateTestName(expectedLocation))
			fmt.Printf("    input:       \"%s\",\n", escapeString(logLine))
			fmt.Printf("    expected:    \"%s\",\n", escapeString(expectedLocation))
			fmt.Printf("    shouldMatch: true,\n")
			fmt.Printf("},\n")
		} else {
			fmt.Printf("❌ FAIL - Expected '%s', got '%s'\n", expectedLocation, location)
		}
	} else {
		fmt.Printf("❌ FAIL - No location found in log line\n")
		
		// Показываем, что было найдено
		fmt.Printf("Regex matches: %d\n", len(matches))
		for i, match := range matches {
			fmt.Printf("  [%d]: %s\n", i, match)
		}
	}
}

func generateTestName(location string) string {
	// Создаем простое имя теста из названия локации
	name := strings.ReplaceAll(location, "'", "")
	name = strings.ReplaceAll(name, " ", "_")
	return name
}

func escapeString(s string) string {
	// Экранируем кавычки и слеши для Go строк
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return s
}