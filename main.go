package main

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/filepicker"
	tea "charm.land/bubbletea/v2"
)

type model struct {
	menuChoice   int
	menuChosen   bool
	filepicker   filepicker.Model
	selectedFile string
	err          error
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return m, tea.Quit
		}
	}

	if !m.menuChosen {
		return updateChoice(m, msg)
	}
	return updateChosen(m, msg)
}

func (m model) View() tea.View {
	if m.err != nil {
		return tea.NewView(fmt.Sprintf("Error: %v\n", m.err))
	}

	if !m.menuChosen {
		return tea.NewView(choicesView(m))
	}
	return tea.NewView(chosenView(m))
}

func main() {
	m := model{}

	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error corriendo el programa: %v", err)
		os.Exit(1)
	}
}
