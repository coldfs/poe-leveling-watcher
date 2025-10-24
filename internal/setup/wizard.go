package setup

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"poe-leveling-watcher/internal/config"
	"poe-leveling-watcher/internal/detector"
)

type Wizard struct {
	config *config.Config
	reader *bufio.Reader
}

func NewWizard(cfg *config.Config) *Wizard {
	return &Wizard{
		config: cfg,
		reader: bufio.NewReader(os.Stdin),
	}
}

func (w *Wizard) Run() error {
	fmt.Println("=== PoE Leveling Watcher - Первичная настройка ===")
	fmt.Println()

	if err := w.setupServerURL(); err != nil {
		return err
	}

	if err := w.setupUserUUID(); err != nil {
		return err
	}

	if err := w.setupGamePath(); err != nil {
		return err
	}

	if err := w.askToRememberSettings(); err != nil {
		return err
	}

	fmt.Println("\nСохранение конфигурации...")
	if err := w.config.Save(); err != nil {
		return fmt.Errorf("ошибка сохранения конфигурации: %w", err)
	}

	fmt.Println("Настройка завершена успешно!")
	return nil
}

func (w *Wizard) setupServerURL() error {
	fmt.Printf("Введите URL сервера для отправки данных")
	if w.config.Server.URL != "" {
		fmt.Printf(" [текущий: %s]", w.config.Server.URL)
	}
	fmt.Print(": ")

	input, err := w.readLine()
	if err != nil {
		return err
	}

	if input != "" {
		w.config.Server.URL = input
	}

	if w.config.Server.URL == "" {
		return fmt.Errorf("URL сервера обязателен для заполнения")
	}

	return nil
}

func (w *Wizard) setupUserUUID() error {
	fmt.Printf("Введите ваш уникальный UUID")
	if w.config.Server.UUID != "" {
		fmt.Printf(" [текущий: %s]", w.config.Server.UUID)
	}
	fmt.Print(": ")

	input, err := w.readLine()
	if err != nil {
		return err
	}

	if input != "" {
		w.config.Server.UUID = input
	}

	if w.config.Server.UUID == "" {
		return fmt.Errorf("UUID пользователя обязателен для заполнения")
	}

	return nil
}

func (w *Wizard) setupGamePath() error {
	fmt.Println("\nПоиск установки Path of Exile...")
	
	detectedPath, err := detector.DetectPOEPath()
	if err == nil {
		fmt.Printf("Найдена установка PoE: %s\n", detectedPath)
		fmt.Print("Использовать найденный путь? [Y/n]: ")
		
		input, err := w.readLine()
		if err != nil {
			return err
		}
		
		if input == "" || strings.ToLower(input) == "y" || strings.ToLower(input) == "yes" {
			w.config.Game.Path = detectedPath
			return nil
		}
	} else {
		fmt.Printf("Автоматическое обнаружение не удалось: %s\n", err.Error())
	}

	fmt.Printf("Введите путь к папке с игрой Path of Exile")
	if w.config.Game.Path != "" {
		fmt.Printf(" [текущий: %s]", w.config.Game.Path)
	}
	fmt.Print(": ")

	input, err := w.readLine()
	if err != nil {
		return err
	}

	if input != "" {
		w.config.Game.Path = input
	}

	if w.config.Game.Path == "" {
		return fmt.Errorf("путь к игре обязателен для заполнения")
	}

	fmt.Println("Проверка пути к игре...")
	tempConfig := *w.config
	if err := tempConfig.Validate(); err != nil {
		return fmt.Errorf("неверный путь к игре: %w", err)
	}

	fmt.Println("Путь к игре корректен!")
	return nil
}

func (w *Wizard) askToRememberSettings() error {
	fmt.Print("\nЗапомнить настройки и не спрашивать при следующих запусках? [Y/n]: ")
	
	input, err := w.readLine()
	if err != nil {
		return err
	}

	if input == "" || strings.ToLower(input) == "y" || strings.ToLower(input) == "yes" {
		w.config.Settings.SetupCompleted = true
		w.config.Settings.AskOnStartup = false
	} else {
		w.config.Settings.SetupCompleted = true
		w.config.Settings.AskOnStartup = true
	}

	return nil
}

func (w *Wizard) readLine() (string, error) {
	line, err := w.reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func IsSetupRequired(cfg *config.Config) bool {
	if !cfg.Settings.SetupCompleted {
		return true
	}
	
	if cfg.Settings.AskOnStartup {
		return true
	}
	
	if err := cfg.Validate(); err != nil {
		return true
	}
	
	return false
}