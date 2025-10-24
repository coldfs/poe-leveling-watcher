package detector

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

var commonPaths = []string{
	`C:\Program Files (x86)\Steam\steamapps\common\Path of Exile`,
	`C:\Program Files\Steam\steamapps\common\Path of Exile`,
	`C:\Steam\steamapps\common\Path of Exile`,
	`D:\Steam\steamapps\common\Path of Exile`,
	`E:\Steam\steamapps\common\Path of Exile`,
	`C:\Program Files\Grinding Gear Games\Path of Exile`,
	`C:\Program Files (x86)\Grinding Gear Games\Path of Exile`,
}

func DetectPOEPath() (string, error) {
	fmt.Println("Searching for Path of Exile installation...")
	
	// Сначала проверяем обычные пути
	fmt.Println("Checking common installation paths:")
	for _, path := range commonPaths {
		fmt.Printf("  Checking: %s\n", path)
		if isValidPOEPath(path) {
			fmt.Printf("  ✓ Found valid PoE installation at: %s\n", path)
			return path, nil
		}
	}

	// Затем ищем через реестр Steam
	fmt.Println("Searching through Steam registry...")
	steamPath, err := detectSteamPath()
	if err == nil {
		fmt.Printf("  Steam found at: %s\n", steamPath)
		poePath := filepath.Join(steamPath, "steamapps", "common", "Path of Exile")
		fmt.Printf("  Checking Steam PoE path: %s\n", poePath)
		if isValidPOEPath(poePath) {
			fmt.Printf("  ✓ Found valid PoE installation at: %s\n", poePath)
			return poePath, nil
		}
	} else {
		fmt.Printf("  Steam not found in registry: %v\n", err)
	}

	// Ищем дополнительные Steam библиотеки
	fmt.Println("Searching additional Steam library folders...")
	if steamPath != "" {
		additionalPaths := findSteamLibraryFolders(steamPath)
		for _, libPath := range additionalPaths {
			poePath := filepath.Join(libPath, "steamapps", "common", "Path of Exile")
			fmt.Printf("  Checking library path: %s\n", poePath)
			if isValidPOEPath(poePath) {
				fmt.Printf("  ✓ Found valid PoE installation at: %s\n", poePath)
				return poePath, nil
			}
		}
	}

	return "", fmt.Errorf("Path of Exile installation not found. Please manually specify the path.")
}

func isValidPOEPath(path string) bool {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Printf("    - Directory does not exist\n")
		return false
	}

	// Проверяем различные варианты исполняемых файлов PoE
	exeFiles := []string{
		"PathOfExile.exe",
		"PathOfExile_x64.exe", 
		"PathOfExileSteam.exe",
		"PathOfExile_x64Steam.exe",
	}
	
	exeFound := false
	for _, exeFile := range exeFiles {
		exePath := filepath.Join(path, exeFile)
		if _, err := os.Stat(exePath); err == nil {
			fmt.Printf("    - Found executable: %s\n", exeFile)
			exeFound = true
			break
		}
	}
	
	if !exeFound {
		fmt.Printf("    - No PoE executable found\n")
		return false
	}

	// Проверяем папку logs
	logsDir := filepath.Join(path, "logs")
	if _, err := os.Stat(logsDir); os.IsNotExist(err) {
		fmt.Printf("    - Logs directory not found\n")
		return false
	}

	// Дополнительно проверяем наличие Client.txt (может не существовать, если игра не запускалась)
	clientLogPath := filepath.Join(logsDir, "Client.txt")
	if _, err := os.Stat(clientLogPath); os.IsNotExist(err) {
		fmt.Printf("    - Client.txt not found (will be created when PoE runs)\n")
	} else {
		fmt.Printf("    - Client.txt found\n")
	}

	return true
}

func detectSteamPath() (string, error) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, registry.QUERY_VALUE)
	if err != nil {
		key, err = registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Valve\Steam`, registry.QUERY_VALUE)
		if err != nil {
			return "", fmt.Errorf("steam registry key not found: %w", err)
		}
	}
	defer key.Close()

	installPath, _, err := key.GetStringValue("InstallPath")
	if err != nil {
		return "", fmt.Errorf("steam install path not found: %w", err)
	}

	installPath = strings.ReplaceAll(installPath, "/", "\\")
	
	return installPath, nil
}

func findSteamLibraryFolders(steamPath string) []string {
	var libraryPaths []string
	
	configPath := filepath.Join(steamPath, "steamapps", "libraryfolders.vdf")
	if _, err := os.Stat(configPath); err != nil {
		return libraryPaths
	}
	
	file, err := os.Open(configPath)
	if err != nil {
		return libraryPaths
	}
	defer file.Close()
	
	// Простой парсинг VDF файла для поиска путей
	content := make([]byte, 10240)
	n, err := file.Read(content)
	if err != nil {
		return libraryPaths
	}
	
	text := string(content[:n])
	lines := strings.Split(text, "\n")
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, `"path"`) {
			// Ищем строки вида: "path"		"D:\\SteamLibrary"
			parts := strings.Split(line, `"`)
			if len(parts) >= 4 && parts[1] == "path" {
				path := strings.ReplaceAll(parts[3], `\\`, `\`)
				if path != steamPath { // Не добавляем основную папку Steam повторно
					libraryPaths = append(libraryPaths, path)
				}
			}
		}
	}
	
	return libraryPaths
}