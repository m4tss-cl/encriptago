package main

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/filepicker"
	tea "charm.land/bubbletea/v2"
)

func updateChoice(m model, msg tea.Msg) (model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "j", "down":
			m.menuChoice++
			if m.menuChoice > 3 {
				m.menuChoice = 3
			}
		case "k", "up":
			m.menuChoice--
			if m.menuChoice < 0 {
				m.menuChoice = 0
			}
		case "enter":
			fpModel := filepicker.New()
			fpModel.CurrentDirectory, _ = os.UserHomeDir()
			fpModel.SetHeight(20)
			switch m.menuChoice {
			case 1, 3:
				fpModel.FileAllowed = false
				fpModel.DirAllowed = true
			}
			m.filepicker = fpModel
			m.menuChosen = true

			return m, m.filepicker.Init()
		}
	}

	return m, nil
}

// TODO llevar a filepicker
func updateChosen(m model, msg tea.Msg) (model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "s":
			m.selectedFile = m.filepicker.HighlightedPath()
			if m.menuChoice == 0 || m.menuChoice == 2 {
				m.err = encriptarArchivo(m.selectedFile)
			} else {
				m.err = encriptarDirectorio(m.selectedFile)
			}
			return m, m.filepicker.Init()
		}
	}

	var cmd tea.Cmd
	m.filepicker, cmd = m.filepicker.Update(msg)
	if didSelect, path := m.filepicker.DidSelectFile(msg); didSelect {
		if m.menuChoice == 0 || m.menuChoice == 2 {
			m.selectedFile = path
			err := encriptarArchivo(path)
			if err != nil {
				m.err = err
			}
			return m, m.filepicker.Init()
		}
	}

	return m, cmd
}

func chosenView(m model) string {
	switch c := m.menuChoice; c {
	case 0:
		return fmt.Sprintf("Selecciona un archivo para encriptar:\n\n%s\n\n%s", m.filepicker.View(), helpText(m.menuChosen, m.menuChoice))
	case 1:
		return fmt.Sprintf("Selecciona una carpeta para encriptar:\n\n%s\n\n%s", m.filepicker.View(), helpText(m.menuChosen, m.menuChoice))
	case 2:
		return fmt.Sprintf("Selecciona un archivo para desencriptar:\n\n%s\n\n%s", m.filepicker.View(), helpText(m.menuChosen, m.menuChoice))
	case 3:
		return fmt.Sprintf("Selecciona una carpeta para desencriptar:\n\n%s\n\n%s", m.filepicker.View(), helpText(m.menuChosen, m.menuChoice))
	}

	return ""
}

// VISTAS ELECCION

func choicesView(m model) string {
	c := m.menuChoice

	choices := fmt.Sprintf(
		"%s\n%s\n%s\n%s",
		checkbox("Encriptar Archivo", c == 0),
		checkbox("Encriptar carpeta", c == 1),
		checkbox("Desencriptar Archivo", c == 2),
		checkbox("Desencriptar carpeta", c == 3),
	)

	return fmt.Sprintf("%s\n\n%s", choices, helpText(m.menuChosen, m.menuChoice))
}

func checkbox(label string, checked bool) string {
	if checked {
		return fmt.Sprintf("[x] %s", label)
	}
	return fmt.Sprintf("[ ] %s", label)
}

func helpText(menuChosen bool, menuChoice int) string {
	if !menuChosen {
		return `↑/↓: navegar | Enter: seleccionar | q: salir`
	}
	if menuChoice == 0 || menuChoice == 2 {
		return "↑/↓: navegar | Enter/s: encriptar | q: salir"
	} else {
		return "↑/↓: navegar | Enter: abrir carpeta | s: encriptar | q: salir"
	}
}
