package view

import (
	"fmt"
	"mmm/client"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	cli       *client.Client
	responses chan string
}

type secondTick time.Time

func Start() error {
	cli := client.Client{}
	m := model{}
	m.cli = &cli

	program := tea.NewProgram(m)
	err := m.cli.Connect()
	if err != nil {
		return err
	}
	defer m.cli.Close()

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

		case "i":
			m.cli.GetPlaylist()
		}

	case secondTick:
		fmt.Print("tick")
		return m, TickEverySecond()
	}

	return m, nil
}

func (m model) View() string {
	return "hello world\n\npress q to quit\n"
}
