package internals

import (
	"fmt"

	"github.com/chann44/teade/types"
	"github.com/chann44/teade/ui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type AppState int
type WalletScreenState int
type MarketScreenState int
type PortfolioScreenState int

const (
	AppHome AppState = iota
	AppWallet
	AppMarket
	AppPortfolio
)

const (
	WalletScreenHome WalletScreenState = iota
	WalletScreenDeposit
	WalletScreenWithdraw
	WalletScreenTransfer
	WalletScreenSettings
)

const (
	MarketScreenHome MarketScreenState = iota
	MarketTokenList
	MarketTokenDetail
	MarketScreenBuy
	MarketScreenSell
	MarketUserPositions
)

const (
	PortfolioScreenHome PortfolioScreenState = iota
)

var UserTokens types.UsertokenList = []types.UserToken{
	{
		Name:       "Ethereum",
		Symbol:     "ETH",
		Price:      100.0,
		Balance:    100.0,
		BalanceUSD: 100.0,
	},
}

type WalletState struct {
	state   WalletScreenState
	cursor  int
	chocies []string
	address string
}

type Model struct {
	width     int
	height    int
	state     AppState
	appCursor int
	wallet    WalletState
}

func NewModel() Model {
	m := Model{
		state:     AppWallet,
		appCursor: 0,
		wallet: WalletState{
			state:  WalletScreenHome,
			cursor: 0,
			chocies: []string{
				"Import Wallet",
				"Export Wallet",
			},
			address: "0x1234567890123456789012345678901234567890",
		},
	}

	return m

}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) View() string {
	var view string
	footer := lipgloss.NewStyle().
		Foreground(subtext1).
		Background(surface0).
		Width(m.width).
		Padding(0, 1).Align(lipgloss.Center).
		Render(fmt.Sprintf("Press q to quit <|> esc to go back <|> use the arrow or Vim keys to navigate w:%d h:%d", m.width, m.height))
	viewHeight := m.height - lipgloss.Height(footer)
	viewStyles := lipgloss.NewStyle().Width(m.width).Height(viewHeight)
	switch m.state {
	case AppHome:
		view = ViewHome()
	case AppWallet:
		view = m.ViewWallet()
	case AppMarket:
		view = ViewMarket()
	case AppPortfolio:
		view = ViewPortfolio()
	}
	return lipgloss.JoinVertical(lipgloss.Left, viewStyles.Render(view), footer)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch m.state {
		case AppHome:
			return m.UpdateHomeScreen(msg)
		case AppWallet:
			return m.UpdateWalletScreen(msg)
		case AppMarket:
			return m.UpdateMarketScreen(msg)
		case AppPortfolio:
			return m.UpdatePortfolioScreen(msg)
		}
	}
	return m, nil
}

func ViewHome() string {
	return "Home"
}

func (m Model) ViewWallet() string {
	header := lipgloss.NewStyle().Width(m.width-1).Align(lipgloss.Center).Border(lipgloss.NormalBorder(), false, false, true, false).BorderForeground(blue).Render("Wallet")

	address := lipgloss.NewStyle().
		Padding(1, 2).
		Render(fmt.Sprintf("Address: %s", m.wallet.address))

	network := lipgloss.NewStyle().
		Padding(0, 2).
		Render(fmt.Sprintf("Network: %s", "Ethereum"))

	connected := lipgloss.NewStyle().
		Padding(0, 2).
		Foreground(green).
		Width(m.width).
		Render(fmt.Sprintf("Connected: %s", "Yes"))
	networkAndConnected := lipgloss.JoinHorizontal(lipgloss.Top, network, connected)

	BalanceSectionHeader := lipgloss.NewStyle().Width(m.width-1).Align(lipgloss.Center).Border(lipgloss.NormalBorder(), false, false, true, false).BorderForeground(blue).PaddingTop(1).Render("Wallet Balance")

	Balance := lipgloss.NewStyle().
		Padding(1, 2).
		Render(fmt.Sprintf("Balance: %s", "0.00"))

	BalanceUSD := lipgloss.NewStyle().
		Padding(0, 2).
		Render(fmt.Sprintf("Balance USD: %s", "$0.00"))

	balanceSection := lipgloss.JoinVertical(lipgloss.Left, Balance, BalanceUSD)

	tokenSection := ui.ViewUserTokenList(m.width, UserTokens)

	// Add reset codes between each section to prevent color bleeding
	headerWithReset := header + "\x1b[0m"
	addressWithReset := address + "\x1b[0m"
	networkAndConnectedWithReset := networkAndConnected + "\x1b[0m"
	BalanceSectionHeaderWithReset := BalanceSectionHeader + "\x1b[0m"
	balanceSectionWithReset := balanceSection + "\x1b[0m"
	tokenSectionWithReset := tokenSection + "\x1b[0m"

	return lipgloss.JoinVertical(
		lipgloss.Left,
		headerWithReset,
		addressWithReset,
		networkAndConnectedWithReset,
		BalanceSectionHeaderWithReset,
		balanceSectionWithReset,
		tokenSectionWithReset,
	) + "\x1b[0m" // Final reset to ensure styles don't bleed

}

func ViewMarket() string {
	return "Market"
}

func ViewPortfolio() string {
	return "Portfolio"
}

func (m Model) UpdateHomeScreen(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			return m, tea.Quit
		case "H", "1":
			m.state = AppHome
			return m, nil
		case "W", "2":
			m.state = AppWallet
			return m, nil
		case "M", "3":
			m.state = AppMarket
			return m, nil
		case "P", "4":
			m.state = AppPortfolio
			return m, nil
		}
	}

	return m, nil
}

func (m Model) UpdateWalletScreen(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			m.state = AppHome
			return m, nil
		}
	}
	return m, nil
}

func (m Model) UpdateMarketScreen(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			m.state = AppHome
		}
	}

	return m, nil
}

func (m Model) UpdatePortfolioScreen(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			m.state = AppHome
		}

	}
	return m, nil
}
