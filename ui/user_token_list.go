package ui

import (
	"fmt"

	"github.com/chann44/teade/types"
	"github.com/charmbracelet/lipgloss"
)

func ViewUserTokenList(width int, tokens types.UsertokenList) string {
	const (
		nameWidth       = 20
		symbolWidth     = 10
		priceWidth      = 15
		balanceWidth    = 15
		balanceUSDWidth = 15
	)

	minTableWidth := nameWidth + symbolWidth + priceWidth + balanceWidth + balanceUSDWidth

	headerStyle := lipgloss.NewStyle().
		Width(width).
		Padding(1, 2).
		Bold(true).Foreground(lipgloss.Color("12"))

	cellStyle := lipgloss.NewStyle().
		Padding(0, 2)

	header := lipgloss.JoinHorizontal(
		lipgloss.Top,
		headerStyle.Width(nameWidth).Render("Name"),
		headerStyle.Width(symbolWidth).Render("Symbol"),
		headerStyle.Width(priceWidth).Render("Price ($)"),
		headerStyle.Width(balanceWidth).Render("Balance"),
		headerStyle.Width(balanceUSDWidth).Render("Value ($)"),
	)

	// Build rows
	var rows []string
	for _, token := range tokens {
		row := lipgloss.JoinHorizontal(
			lipgloss.Top,
			cellStyle.Width(nameWidth).Render(token.Name),
			cellStyle.Width(symbolWidth).Render(token.Symbol),
			cellStyle.Width(priceWidth).Render(fmt.Sprintf("%.2f", token.Price)),
			cellStyle.Width(balanceWidth).Render(fmt.Sprintf("%.2f", token.Balance)),
			cellStyle.Width(balanceUSDWidth).Render(fmt.Sprintf("%.2f", token.BalanceUSD)),
		)
		rows = append(rows, row)
	}

	// Combine everything
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		lipgloss.JoinVertical(lipgloss.Left, rows...),
	)

	renderWidth := width
	if renderWidth < minTableWidth {
		renderWidth = minTableWidth
	}

	tableStyle := lipgloss.NewStyle().
		Width(renderWidth)

	return tableStyle.Render(content)
}
