package monitor

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

type LocationEvent struct {
	Location  string
	Timestamp time.Time
}

type LevelEvent struct {
	Level     int
	Timestamp time.Time
}

type Monitor struct {
	filePath        string
	watcher         *fsnotify.Watcher
	file            *os.File
	lastPosition    int64
	locationEvents  chan LocationEvent
	levelEvents     chan LevelEvent
	done            chan struct{}
	locationRegex   *regexp.Regexp
	levelRegex      *regexp.Regexp
}

func NewMonitor(filePath string) (*Monitor, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create file watcher: %w", err)
	}

	locationRegex := regexp.MustCompile(`You have entered (.+)\.`)
	levelRegex := regexp.MustCompile(`is now level (\d+)`)

	return &Monitor{
		filePath:       filePath,
		watcher:        watcher,
		locationEvents: make(chan LocationEvent, 10),
		levelEvents:    make(chan LevelEvent, 10),
		done:           make(chan struct{}),
		locationRegex:  locationRegex,
		levelRegex:     levelRegex,
	}, nil
}

func (m *Monitor) Start() error {
	if err := m.openFile(); err != nil {
		return err
	}

	if err := m.watcher.Add(m.filePath); err != nil {
		return fmt.Errorf("failed to watch file: %w", err)
	}

	go m.watchLoop()
	return nil
}

func (m *Monitor) Stop() {
	close(m.done)
	if m.watcher != nil {
		m.watcher.Close()
	}
	if m.file != nil {
		m.file.Close()
	}
}

func (m *Monitor) LocationEvents() <-chan LocationEvent {
	return m.locationEvents
}

func (m *Monitor) LevelEvents() <-chan LevelEvent {
	return m.levelEvents
}

func (m *Monitor) openFile() error {
	if m.file != nil {
		m.file.Close()
	}

	file, err := os.Open(m.filePath)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	stat, err := file.Stat()
	if err != nil {
		file.Close()
		return fmt.Errorf("failed to get file stats: %w", err)
	}

	m.file = file
	m.lastPosition = stat.Size()
	
	file.Seek(m.lastPosition, io.SeekStart)
	
	return nil
}

func (m *Monitor) readNewLines() error {
	if m.file == nil {
		return nil
	}

	stat, err := m.file.Stat()
	if err != nil {
		return err
	}

	if stat.Size() < m.lastPosition {
		fmt.Println("Log file was rotated or truncated, reopening...")
		if err := m.openFile(); err != nil {
			return err
		}
		return nil
	}

	lineCount := 0
	scanner := bufio.NewScanner(m.file)
	for scanner.Scan() {
		line := scanner.Text()
		lineCount++
		
		// Пытаемся распарсить локацию
		if locationEvent := m.parseLocationLine(line); locationEvent != nil {
			fmt.Printf("[LOCATION] %s\n", locationEvent.Location)
			select {
			case m.locationEvents <- *locationEvent:
			case <-m.done:
				return nil
			default:
				fmt.Printf("[WARNING] Location event queue is full\n")
			}
		}

		// Пытаемся распарсить уровень
		if levelEvent := m.parseLevelLine(line); levelEvent != nil {
			fmt.Printf("[LEVEL] %d\n", levelEvent.Level)
			select {
			case m.levelEvents <- *levelEvent:
			case <-m.done:
				return nil
			default:
				fmt.Printf("[WARNING] Level event queue is full\n")
			}
		}
	}


	if err := scanner.Err(); err != nil {
		return err
	}

	pos, err := m.file.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	m.lastPosition = pos

	return nil
}

func (m *Monitor) parseLocationLine(line string) *LocationEvent {
	matches := m.locationRegex.FindStringSubmatch(line)
	if len(matches) < 2 {
		return nil
	}

	location := strings.TrimSpace(matches[1])
	if location == "" {
		return nil
	}

	return &LocationEvent{
		Location:  location,
		Timestamp: time.Now(),
	}
}

func (m *Monitor) parseLevelLine(line string) *LevelEvent {
	matches := m.levelRegex.FindStringSubmatch(line)
	if len(matches) < 2 {
		return nil
	}

	levelStr := strings.TrimSpace(matches[1])
	level := 0
	if n, err := fmt.Sscanf(levelStr, "%d", &level); n != 1 || err != nil {
		return nil
	}

	// Валидация уровня (1-100)
	if level < 1 || level > 100 {
		return nil
	}

	return &LevelEvent{
		Level:     level,
		Timestamp: time.Now(),
	}
}

func (m *Monitor) watchLoop() {
	defer func() {
		close(m.locationEvents)
		close(m.levelEvents)
	}()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-m.done:
			return

		case event, ok := <-m.watcher.Events:
			if !ok {
				return
			}
			
			if event.Op&fsnotify.Write == fsnotify.Write {
				if err := m.readNewLines(); err != nil {
					fmt.Printf("Error reading new lines: %v\n", err)
				}
			}

		case err, ok := <-m.watcher.Errors:
			if !ok {
				return
			}
			fmt.Printf("File watcher error: %v\n", err)

		case <-ticker.C:
			if err := m.readNewLines(); err != nil {
				fmt.Printf("Error reading new lines: %v\n", err)
			}
		}
	}
}