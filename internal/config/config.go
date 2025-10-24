package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/ini.v1"
)

type Config struct {
	Server   ServerConfig   `ini:"server"`
	Game     GameConfig     `ini:"game"`
	Settings SettingsConfig `ini:"settings"`
}

type ServerConfig struct {
	URL  string `ini:"url"`
	UUID string `ini:"uuid"`
}

type GameConfig struct {
	Path string `ini:"path"`
}

type SettingsConfig struct {
	SetupCompleted bool `ini:"setup_completed"`
	AutoDetectPath bool `ini:"auto_detect_path"`
	AskOnStartup   bool `ini:"ask_on_startup"`
}

const ConfigFileName = "config.ini"

func GetConfigPath() string {
	execPath, err := os.Executable()
	if err != nil {
		return ConfigFileName
	}
	return filepath.Join(filepath.Dir(execPath), ConfigFileName)
}

func Load() (*Config, error) {
	configPath := GetConfigPath()
	
	cfg := &Config{
		Server: ServerConfig{
			URL:  "https://poe-leveling-2cd97c7ba1e2.herokuapp.com",
			UUID: "",
		},
		Game: GameConfig{
			Path: "",
		},
		Settings: SettingsConfig{
			SetupCompleted: false,
			AutoDetectPath: true,
			AskOnStartup:   true,
		},
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return cfg, nil
	}

	iniFile, err := ini.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config file: %w", err)
	}

	err = iniFile.MapTo(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return cfg, nil
}

func (c *Config) Save() error {
	configPath := GetConfigPath()
	
	cfg := ini.Empty()
	err := ini.ReflectFrom(cfg, c)
	if err != nil {
		return fmt.Errorf("failed to convert config to ini: %w", err)
	}

	err = cfg.SaveTo(configPath)
	if err != nil {
		return fmt.Errorf("failed to save config file: %w", err)
	}

	return nil
}

func (c *Config) Validate() error {
	if c.Server.URL == "" {
		return fmt.Errorf("server URL is required")
	}
	
	if c.Server.UUID == "" {
		return fmt.Errorf("user UUID is required")
	}
	
	if c.Game.Path == "" {
		return fmt.Errorf("game path is required")
	}
	
	if _, err := os.Stat(c.Game.Path); os.IsNotExist(err) {
		return fmt.Errorf("game path does not exist: %s", c.Game.Path)
	}
	
	// Проверяем существование папки logs
	logsDir := filepath.Join(c.Game.Path, "logs")
	if _, err := os.Stat(logsDir); os.IsNotExist(err) {
		return fmt.Errorf("logs directory not found in game path: %s", logsDir)
	}
	
	// Client.txt может не существовать, если игра ещё не запускалась
	// Это нормально, файл создастся при первом запуске PoE
	
	return nil
}

func (c *Config) GetClientLogPath() string {
	return filepath.Join(c.Game.Path, "logs", "Client.txt")
}