package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	appaccount "github.com/suljis/fin/internal/application/account"
	"github.com/suljis/fin/internal/bootstrap"
	queryaccount "github.com/suljis/fin/internal/query/account"
	querycurrency "github.com/suljis/fin/internal/query/currency"
	"github.com/suljis/fin/internal/query/readmodel"
)

const (
	defaultPage     = 1
	defaultPageSize = 100
	formFieldCount  = 2
)

type tab int

const (
	tabAccounts tab = iota
	tabCurrencies
	tabHelp
)

var tabs = []string{"Accounts", "Currencies", "Help"}

type styles struct {
	app         lipgloss.Style
	title       lipgloss.Style
	tab         lipgloss.Style
	activeTab   lipgloss.Style
	panel       lipgloss.Style
	row         lipgloss.Style
	activeRow   lipgloss.Style
	label       lipgloss.Style
	muted       lipgloss.Style
	success     lipgloss.Style
	danger      lipgloss.Style
	shortcut    lipgloss.Style
	input       lipgloss.Style
	activeInput lipgloss.Style
}

type model struct {
	deps *bootstrap.AppDependencies

	styles styles
	width  int
	height int

	activeTab        tab
	selectedAccount  int
	selectedCurrency int

	accounts        []readmodel.AccountView
	accountTotal    int
	accountsLoading bool
	accountsErr     error

	currencies        []readmodel.CurrencyView
	currencyTotal     int
	currenciesLoading bool
	currenciesErr     error

	formOpen  bool
	formFocus int
	form      accountForm

	status     string
	statusKind statusKind
}

type accountForm struct {
	name         string
	currencyCode string
}

type statusKind int

const (
	statusNeutral statusKind = iota
	statusOK
	statusError
)

type accountsLoadedMsg struct {
	list readmodel.AccountList
	err  error
}

type currenciesLoadedMsg struct {
	list readmodel.CurrencyList
	err  error
}

type accountCreatedMsg struct {
	name string
	err  error
}

func main() {
	deps, err := bootstrap.BuildAppDependencies()
	if err != nil {
		fmt.Fprintf(os.Stderr, "build tui dependencies: %v\n", err)
		os.Exit(1)
	}

	if _, err := tea.NewProgram(newModel(deps)).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "run tui: %v\n", err)
		os.Exit(1)
	}
}

func newModel(deps *bootstrap.AppDependencies) model {
	return model{
		deps:              deps,
		styles:            newStyles(),
		activeTab:         tabAccounts,
		accountsLoading:   true,
		currenciesLoading: true,
		status:            "Loading accounts and currencies...",
	}
}

func newStyles() styles {
	border := lipgloss.Color("#3b4252")
	blue := lipgloss.Color("#7aa2f7")
	green := lipgloss.Color("#9ece6a")
	red := lipgloss.Color("#f7768e")
	muted := lipgloss.Color("#7f849c")
	text := lipgloss.Color("#c0caf5")

	return styles{
		app: lipgloss.NewStyle().
			Foreground(text).
			Background(lipgloss.Color("#111318")),
		title: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#ffffff")).
			Background(lipgloss.Color("#1f2335")).
			Padding(0, 1),
		tab: lipgloss.NewStyle().
			Foreground(muted).
			Padding(0, 2),
		activeTab: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#111318")).
			Background(blue).
			Padding(0, 2),
		panel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(border).
			Padding(1, 2),
		row: lipgloss.NewStyle().
			Padding(0, 1),
		activeRow: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ffffff")).
			Background(lipgloss.Color("#2a3147")).
			Padding(0, 1),
		label: lipgloss.NewStyle().
			Foreground(blue).
			Bold(true),
		muted: lipgloss.NewStyle().
			Foreground(muted),
		success: lipgloss.NewStyle().
			Foreground(green),
		danger: lipgloss.NewStyle().
			Foreground(red),
		shortcut: lipgloss.NewStyle().
			Foreground(blue).
			Bold(true),
		input: lipgloss.NewStyle().
			Foreground(text).
			Border(lipgloss.NormalBorder()).
			BorderForeground(border).
			Padding(0, 1),
		activeInput: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ffffff")).
			Border(lipgloss.NormalBorder()).
			BorderForeground(blue).
			Padding(0, 1),
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.loadAccounts(), m.loadCurrencies())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case accountsLoadedMsg:
		m.accountsLoading = false
		m.accountsErr = msg.err
		if msg.err != nil {
			m.status = "Could not load accounts: " + msg.err.Error()
			m.statusKind = statusError
			return m, nil
		}
		m.accounts = msg.list.Accounts
		m.accountTotal = msg.list.Total
		m.selectedAccount = clampSelection(m.selectedAccount, len(m.accounts))
		m.markReady()
		return m, nil
	case currenciesLoadedMsg:
		m.currenciesLoading = false
		m.currenciesErr = msg.err
		if msg.err != nil {
			m.status = "Could not load currencies: " + msg.err.Error()
			m.statusKind = statusError
			return m, nil
		}
		m.currencies = msg.list.Currencies
		m.currencyTotal = msg.list.Total
		m.selectedCurrency = clampSelection(m.selectedCurrency, len(m.currencies))
		m.markReady()
		return m, nil
	case accountCreatedMsg:
		if msg.err != nil {
			m.status = "Account was not created: " + msg.err.Error()
			m.statusKind = statusError
			return m, nil
		}
		m.formOpen = false
		m.form = accountForm{}
		m.formFocus = 0
		m.status = "Created account " + msg.name + "."
		m.statusKind = statusOK
		m.accountsLoading = true
		return m, m.loadAccounts()
	default:
		return m, nil
	}
}

func (m model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	if m.formOpen {
		return m.handleFormKey(msg)
	}

	switch key {
	case "q":
		return m, tea.Quit
	case "tab", "right", "l":
		m.activeTab = tab((int(m.activeTab) + 1) % len(tabs))
		return m, nil
	case "shift+tab", "left", "h":
		m.activeTab = tab((int(m.activeTab) + len(tabs) - 1) % len(tabs))
		return m, nil
	case "up", "k":
		m.moveSelection(-1)
		return m, nil
	case "down", "j":
		m.moveSelection(1)
		return m, nil
	case "r":
		m.status = "Refreshing data..."
		m.statusKind = statusNeutral
		m.accountsLoading = true
		m.currenciesLoading = true
		return m, tea.Batch(m.loadAccounts(), m.loadCurrencies())
	case "a":
		if m.activeTab == tabAccounts {
			m.formOpen = true
			m.formFocus = 0
			m.status = "Create account: enter name and currency code."
			m.statusKind = statusNeutral
		}
		return m, nil
	case "?":
		m.activeTab = tabHelp
		return m, nil
	default:
		return m, nil
	}
}

func (m model) handleFormKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "esc":
		m.formOpen = false
		m.status = "Create account canceled."
		m.statusKind = statusNeutral
		return m, nil
	case "tab", "down":
		m.formFocus = (m.formFocus + 1) % formFieldCount
		return m, nil
	case "shift+tab", "up":
		m.formFocus = (m.formFocus + formFieldCount - 1) % formFieldCount
		return m, nil
	case "enter":
		if m.formFocus == 0 {
			m.formFocus = 1
			return m, nil
		}
		name := strings.TrimSpace(m.form.name)
		currencyCode := strings.ToUpper(strings.TrimSpace(m.form.currencyCode))
		if name == "" {
			m.status = "Account name is required."
			m.statusKind = statusError
			m.formFocus = 0
			return m, nil
		}
		if currencyCode == "" {
			m.status = "Currency code is required."
			m.statusKind = statusError
			m.formFocus = 1
			return m, nil
		}
		m.status = "Creating account..."
		m.statusKind = statusNeutral
		return m, m.createAccount(name, currencyCode)
	case "backspace", "ctrl+h":
		m.updateFocusedField(func(value string) string {
			runes := []rune(value)
			if len(runes) == 0 {
				return value
			}
			return string(runes[:len(runes)-1])
		})
		return m, nil
	case "ctrl+u":
		m.updateFocusedField(func(string) string {
			return ""
		})
		return m, nil
	default:
		text := msg.Key().Text
		if text == "" {
			return m, nil
		}
		m.updateFocusedField(func(value string) string {
			if m.formFocus == 1 {
				return strings.ToUpper(value + text)
			}
			return value + text
		})
		return m, nil
	}
}

func (m *model) updateFocusedField(update func(string) string) {
	if m.formFocus == 0 {
		m.form.name = update(m.form.name)
		return
	}
	m.form.currencyCode = update(m.form.currencyCode)
}

func (m *model) moveSelection(delta int) {
	switch m.activeTab {
	case tabAccounts:
		m.selectedAccount = clampSelection(m.selectedAccount+delta, len(m.accounts))
	case tabCurrencies:
		m.selectedCurrency = clampSelection(m.selectedCurrency+delta, len(m.currencies))
	case tabHelp:
	}
}

func (m *model) markReady() {
	if m.statusKind != statusNeutral {
		return
	}
	if m.accountsLoading || m.currenciesLoading || m.accountsErr != nil || m.currenciesErr != nil {
		return
	}
	m.status = "Ready. Press ? for shortcuts."
	m.statusKind = statusNeutral
}

func clampSelection(selected int, length int) int {
	if length == 0 {
		return 0
	}
	if selected < 0 {
		return 0
	}
	if selected >= length {
		return length - 1
	}
	return selected
}

func (m model) loadAccounts() tea.Cmd {
	return func() tea.Msg {
		list, err := m.deps.AccountQueryHandler().ListAccounts(
			context.Background(),
			queryaccount.ListAccountsQuery{Page: defaultPage, PageSize: defaultPageSize},
		)
		return accountsLoadedMsg{list: list, err: err}
	}
}

func (m model) loadCurrencies() tea.Cmd {
	return func() tea.Msg {
		list, err := m.deps.CurrencyQueryHandler().ListCurrencies(
			context.Background(),
			querycurrency.ListCurrenciesQuery{Page: defaultPage, PageSize: defaultPageSize},
		)
		return currenciesLoadedMsg{list: list, err: err}
	}
}

func (m model) createAccount(name string, currencyCode string) tea.Cmd {
	return func() tea.Msg {
		_, err := m.deps.AccountCommandHandler().CreateAccount(
			context.Background(),
			appaccount.CreateAccountCommand{Name: name, CurrencyCode: currencyCode},
		)
		return accountCreatedMsg{name: name, err: err}
	}
}

func (m model) View() tea.View {
	content := m.render()
	view := tea.NewView(content)
	view.AltScreen = true
	view.WindowTitle = "fin tui"
	return view
}

func (m model) render() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	header := m.renderHeader()
	tabs := m.renderTabs()
	bodyHeight := max(8, m.height-lipgloss.Height(header)-lipgloss.Height(tabs)-3)
	body := m.renderBody(max(20, m.width), bodyHeight)
	status := m.renderStatus()

	screen := lipgloss.JoinVertical(lipgloss.Left, header, tabs, body, status)
	return m.styles.app.Width(m.width).Height(m.height).Render(screen)
}

func (m model) renderHeader() string {
	title := "Fin TUI"
	subtitle := m.styles.muted.Render("accounts and currencies")
	line := title + "  " + subtitle
	return m.styles.title.Width(m.width).Render(line)
}

func (m model) renderTabs() string {
	rendered := make([]string, 0, len(tabs))
	for i, name := range tabs {
		style := m.styles.tab
		if tab(i) == m.activeTab {
			style = m.styles.activeTab
		}
		rendered = append(rendered, style.Render(name))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, rendered...)
}

func (m model) renderBody(width int, height int) string {
	var body string
	switch m.activeTab {
	case tabAccounts:
		body = m.renderAccounts(width - 6)
	case tabCurrencies:
		body = m.renderCurrencies(width - 6)
	case tabHelp:
		body = m.renderHelp(width - 6)
	}
	if m.formOpen {
		body = lipgloss.JoinVertical(lipgloss.Left, body, "", m.renderAccountForm(width-6))
	}
	return m.styles.panel.Width(width - 2).Height(height).Render(body)
}

func (m model) renderAccounts(width int) string {
	lines := []string{
		m.styles.label.Render("Accounts"),
		m.styles.muted.Render(fmt.Sprintf("%d account(s). Press a to create one.", m.accountTotal)),
		"",
	}
	if m.accountsLoading {
		lines = append(lines, "Loading accounts...")
		return strings.Join(lines, "\n")
	}
	if m.accountsErr != nil {
		lines = append(lines, m.styles.danger.Render(m.accountsErr.Error()))
		return strings.Join(lines, "\n")
	}
	if len(m.accounts) == 0 {
		lines = append(lines, m.styles.muted.Render("No accounts yet. Press a to add your first account."))
		return strings.Join(lines, "\n")
	}

	header := fitColumns(width, "Name", "Currency", "UUID")
	lines = append(lines, m.styles.muted.Render(header))
	for i, account := range m.accounts {
		row := fitColumns(
			width,
			account.Name,
			account.Currency.Code+" "+account.Currency.Symbol,
			account.UUID.String(),
		)
		style := m.styles.row
		if i == m.selectedAccount {
			style = m.styles.activeRow
		}
		lines = append(lines, style.Width(width).Render(row))
	}
	return strings.Join(lines, "\n")
}

func (m model) renderCurrencies(width int) string {
	lines := []string{
		m.styles.label.Render("Currencies"),
		m.styles.muted.Render(fmt.Sprintf("%d supported currency/currencies.", m.currencyTotal)),
		"",
	}
	if m.currenciesLoading {
		lines = append(lines, "Loading currencies...")
		return strings.Join(lines, "\n")
	}
	if m.currenciesErr != nil {
		lines = append(lines, m.styles.danger.Render(m.currenciesErr.Error()))
		return strings.Join(lines, "\n")
	}
	if len(m.currencies) == 0 {
		lines = append(lines, m.styles.muted.Render("No currencies are available."))
		return strings.Join(lines, "\n")
	}

	header := fitColumns(width, "Code", "Symbol", "Name")
	lines = append(lines, m.styles.muted.Render(header))
	for i, currency := range m.currencies {
		row := fitColumns(width, currency.Code, currency.Symbol, currency.Name)
		style := m.styles.row
		if i == m.selectedCurrency {
			style = m.styles.activeRow
		}
		lines = append(lines, style.Width(width).Render(row))
	}
	return strings.Join(lines, "\n")
}

func (m model) renderHelp(width int) string {
	shortcuts := []struct {
		key  string
		text string
	}{
		{"tab / shift+tab", "switch tabs"},
		{"j/k or arrows", "move selection"},
		{"a", "create account on Accounts tab"},
		{"enter", "advance or submit the create-account form"},
		{"esc", "close the create-account form"},
		{"r", "refresh accounts and currencies"},
		{"?", "open this help tab"},
		{"q / ctrl+c", "quit"},
	}

	lines := []string{
		m.styles.label.Render("Keyboard Shortcuts"),
		m.styles.muted.Render("This prototype is keyboard-only and keeps tab state isolated for future sections."),
		"",
	}
	for _, shortcut := range shortcuts {
		key := m.styles.shortcut.Width(18).Render(shortcut.key)
		lines = append(lines, key+" "+shortcut.text)
	}
	lines = append(lines, "", m.styles.muted.Render("New tabs can be added by extending the tab enum, renderer, and key handling."))
	return lipgloss.NewStyle().Width(width).Render(strings.Join(lines, "\n"))
}

func (m model) renderAccountForm(width int) string {
	lines := []string{
		m.styles.label.Render("Create Account"),
		m.styles.muted.Render("Use tab or arrows to switch fields. Enter submits from currency."),
		"",
		m.renderInput(0, "Name", m.form.name, width),
		m.renderInput(1, "Currency", m.form.currencyCode, width),
	}
	return strings.Join(lines, "\n")
}

func (m model) renderInput(index int, label string, value string, width int) string {
	style := m.styles.input
	cursor := ""
	if m.formFocus == index {
		style = m.styles.activeInput
		cursor = " "
	}
	display := value
	if display == "" {
		display = m.styles.muted.Render(" ")
	}
	inputWidth := max(16, width-14)
	return m.styles.muted.Width(10).Render(label) +
		style.Width(inputWidth).Render(display+cursor)
}

func (m model) renderStatus() string {
	status := m.status
	switch m.statusKind {
	case statusOK:
		status = m.styles.success.Render(status)
	case statusError:
		status = m.styles.danger.Render(status)
	case statusNeutral:
		status = m.styles.muted.Render(status)
	}

	shortcuts := []string{
		m.styles.shortcut.Render("tab") + " tabs",
		m.styles.shortcut.Render("j/k") + " move",
		m.styles.shortcut.Render("a") + " add",
		m.styles.shortcut.Render("r") + " refresh",
		m.styles.shortcut.Render("?") + " help",
		m.styles.shortcut.Render("q") + " quit",
	}
	right := strings.Join(shortcuts, "  ")
	gap := strings.Repeat(" ", max(1, m.width-lipgloss.Width(status)-lipgloss.Width(right)-2))
	return m.styles.title.Width(m.width).Render(status + gap + right)
}

func fitColumns(width int, first string, second string, third string) string {
	firstWidth := max(10, width/4)
	secondWidth := max(10, width/5)
	thirdWidth := max(12, width-firstWidth-secondWidth-4)
	return trimCell(first, firstWidth) + "  " +
		trimCell(second, secondWidth) + "  " +
		trimCell(third, thirdWidth)
}

func trimCell(value string, width int) string {
	if lipgloss.Width(value) <= width {
		return lipgloss.NewStyle().Width(width).Render(value)
	}
	if width <= 1 {
		runes := []rune(value)
		return string(runes[:min(width, len(runes))])
	}
	runes := []rune(value)
	for len(runes) > 0 && lipgloss.Width(string(runes)) > width-1 {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "."
}
