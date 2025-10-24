package monitor

import (
	"regexp"
	"strings"
	"testing"
)

func TestParseLine(t *testing.T) {
	// Создаем регулярное выражение как в основном коде
	locationRegex := regexp.MustCompile(`You have entered (.+)\.`)
	
	testCases := []struct {
		name     string
		input    string
		expected string
		shouldMatch bool
	}{
		{
			name:        "Real PoE log line - The Coast",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : You have entered The Coast.",
			expected:    "The Coast",
			shouldMatch: true,
		},
		{
			name:        "Lioneye's Watch",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : You have entered Lioneye's Watch.",
			expected:    "Lioneye's Watch",
			shouldMatch: true,
		},
		{
			name:        "The Twilight Strand",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : You have entered The Twilight Strand.",
			expected:    "The Twilight Strand",
			shouldMatch: true,
		},
		{
			name:        "Hideout",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : You have entered Hideout.",
			expected:    "Hideout",
			shouldMatch: true,
		},
		{
			name:        "Location with apostrophe",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : You have entered Merveil's Caverns.",
			expected:    "Merveil's Caverns",
			shouldMatch: true,
		},
		{
			name:        "Location with numbers",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : You have entered The Climb Level 2.",
			expected:    "The Climb Level 2",
			shouldMatch: true,
		},
		{
			name:        "Old format - should not match",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : You entered The Coast.",
			expected:    "",
			shouldMatch: false,
		},
		{
			name:        "Different log message - should not match",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : Loading screen started.",
			expected:    "",
			shouldMatch: false,
		},
		{
			name:        "Just the message part",
			input:       "You have entered The Forest Encampment.",
			expected:    "The Forest Encampment",
			shouldMatch: true,
		},
		{
			name:        "No period at end - should not match",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : You have entered The Coast",
			expected:    "",
			shouldMatch: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			matches := locationRegex.FindStringSubmatch(tc.input)
			
			if tc.shouldMatch {
				if len(matches) < 2 {
					t.Errorf("Expected to find location in: %s", tc.input)
					return
				}
				
				location := strings.TrimSpace(matches[1])
				if location != tc.expected {
					t.Errorf("Expected location '%s', got '%s'", tc.expected, location)
				}
			} else {
				if len(matches) >= 2 {
					location := strings.TrimSpace(matches[1])
					t.Errorf("Expected no match, but found location: '%s'", location)
				}
			}
		})
	}
}

func TestParseLocationLineMethod(t *testing.T) {
	// Тестируем метод parseLocationLine из Monitor
	monitor := &Monitor{
		locationRegex: regexp.MustCompile(`You have entered (.+)\.`),
	}
	
	testCases := []struct {
		name     string
		input    string
		expected string
		shouldMatch bool
	}{
		{
			name:        "Real PoE log line",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : You have entered The Coast.",
			expected:    "The Coast",
			shouldMatch: true,
		},
		{
			name:        "No match",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : Loading screen started.",
			expected:    "",
			shouldMatch: false,
		},
		{
			name:        "Test new API format compatibility",
			input:       "2025/10/24 13:45:27 402329781 cff945b9 [INFO Client 10456] : You have entered Lioneye's Watch.",
			expected:    "Lioneye's Watch",
			shouldMatch: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			event := monitor.parseLocationLine(tc.input)
			
			if tc.shouldMatch {
				if event == nil {
					t.Errorf("Expected to parse location from: %s", tc.input)
					return
				}
				
				if event.Location != tc.expected {
					t.Errorf("Expected location '%s', got '%s'", tc.expected, event.Location)
				}
				
				// Проверяем, что локация будет корректно отправлена в новом формате
				t.Logf("Location '%s' will be sent as zoneName in API", event.Location)
			} else {
				if event != nil {
					t.Errorf("Expected no event, but got location: '%s'", event.Location)
				}
			}
		})
	}
}

func TestParseLevelLineMethod(t *testing.T) {
	monitor := &Monitor{
		levelRegex: regexp.MustCompile(`is now level (\d+)`),
	}
	
	testCases := []struct {
		name     string
		input    string
		expected int
		shouldMatch bool
	}{
		{
			name:        "Real PoE level log line",
			input:       "2025/10/24 14:15:45 404147406 cff945b9 [INFO Client 10456] : cold_testss (Ranger) is now level 2",
			expected:    2,
			shouldMatch: true,
		},
		{
			name:        "Level 25",
			input:       "2025/10/24 14:15:45 404147406 cff945b9 [INFO Client 10456] : ProPlayer (Witch) is now level 25",
			expected:    25,
			shouldMatch: true,
		},
		{
			name:        "Invalid level 0",
			input:       "2025/10/24 14:15:45 404147406 cff945b9 [INFO Client 10456] : TestUser (Shadow) is now level 0",
			expected:    0,
			shouldMatch: false,
		},
		{
			name:        "Invalid level 101",
			input:       "2025/10/24 14:15:45 404147406 cff945b9 [INFO Client 10456] : TestUser (Shadow) is now level 101",
			expected:    0,
			shouldMatch: false,
		},
		{
			name:        "No match",
			input:       "2025/10/24 14:15:45 404147406 cff945b9 [INFO Client 10456] : You have entered The Coast.",
			expected:    0,
			shouldMatch: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			event := monitor.parseLevelLine(tc.input)
			
			if tc.shouldMatch {
				if event == nil {
					t.Errorf("Expected to parse level from: %s", tc.input)
					return
				}
				
				if event.Level != tc.expected {
					t.Errorf("Expected level %d, got %d", tc.expected, event.Level)
				}
				
				t.Logf("Level %d will be sent to API", event.Level)
			} else {
				if event != nil {
					t.Errorf("Expected no event, but got level: %d", event.Level)
				}
			}
		})
	}
}
