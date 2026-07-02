package view

import (
	"fmt"
	"log"
	"mmm/client"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-runewidth"
)

type model struct {
	cli         *client.Client
	responses   chan string
	width       int
	height      int
	songs       []client.Song
	sceneQueue  SceneQueue
	sceneSearch SceneSearch
	scene       int
}

type secondTick time.Time

func Start() error {
	cli := client.Client{}
	m := model{}
	m.cli = &cli

	err := m.cli.Connect()
	if err != nil {
		return err
	}
	defer m.cli.Close()

	m.songs, err = cli.GetSongs()
	if err != nil {
		log.Println(err)
	}

	program := tea.NewProgram(m, tea.WithAltScreen())
	_, err = program.Run()
	return err
}

func TickEverySecond() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return secondTick(t)
	})
}

func (m model) Init() tea.Cmd {
	return TickEverySecond()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m.updateScreenSize()

	case secondTick:
		return m, TickEverySecond()

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "p":
			m.cli.Pause()
			return m, nil

		case "y":
			m.cli.ToggleSingle()
			return m, nil

		case "r":
			m.cli.ToggleRepeat()
			return m, nil

		case "z":
			m.cli.ToggleRandom()
			return m, nil

		case "j":
			return m.move(1)

		case "k":
			return m.move(-1)
		}
	}

	return m, nil
}

func (m model) move(amount int) (model, tea.Cmd) {
	switch m.scene {
	case SCENE_QUEUE:
		newPos := m.sceneQueue.Position + amount
		if newPos < 0 || newPos >= len(m.songs) {
			break
		}

		m.sceneQueue.Position = newPos
	}

	return m, nil
}

func (m model) updateScreenSize() (model, tea.Cmd) {
	if len(m.songs)+m.sceneQueue.Scroll >= m.height {
		m.sceneQueue.Scroll = max(len(m.songs)-m.height, 0)
	}

	return m, nil
}

func (m model) View() string {
	if m.width < 10 {
		return "Too small!"
	}

	result := strings.Builder{}

	switch m.scene {
	case SCENE_QUEUE:
		for i, song := range m.songs {
			var timeText string
			timeText = fmt.Sprintf("%d:%02d", song.Time/60, song.Time%60)
			fileWidth := m.width - len(timeText)

			fileText := runewidth.FillRight(
				runewidth.Truncate(song.File, fileWidth, "..."),
				fileWidth,
			)

			if i == m.sceneQueue.Position {
				result.WriteString(taint(fileText, 3, 0, true, true))
				result.WriteString(taint(timeText, 2, 0, true, true))
			} else {
				result.WriteString(taint(fileText, 3, 0, false, false))
				result.WriteString(taint(timeText, 2, 0, false, false))
			}

			result.WriteString("\n")
		}
	}

	return result.String()
}

func taint(input string, foreground, background int, bold, reverse bool) string {
	attributes := []string{
		fmt.Sprintf("3%d", foreground),
		fmt.Sprintf("4%d", background),
	}

	if bold {
		attributes = append(attributes, "1")
	}

	if reverse {
		attributes = append(attributes, "7")
	}

	return fmt.Sprintf(
		"\x1b[%sm%s\x1b[0m",
		strings.Join(attributes, ";"),
		input,
	)
}
