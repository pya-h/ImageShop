package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	m := newModel()

	if len(os.Args) > 1 {
		path := os.Args[1]
		img, err := loadImage(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "imgshop: %v\n", err)
			os.Exit(1)
		}
		m.setImage(img, path)
	}

	prog := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := prog.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "imgshop: %v\n", err)
		os.Exit(1)
	}
}
