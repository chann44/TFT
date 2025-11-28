package main

import (
	"fmt"
	"os"

	"github.com/chann44/teade/internals"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	p := tea.NewProgram(internals.NewModel(),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

}
