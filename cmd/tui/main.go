package main

import (
	"fmt"
	"image/color"
	"os"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"
)

type styles struct {
	root          lipgloss.Style
	titleBar      lipgloss.Style
	sidebar       lipgloss.Style
	main          lipgloss.Style
	topbar        lipgloss.Style
	statusbar     lipgloss.Style
	panel         lipgloss.Style
	panelTitle    lipgloss.Style
	tabActive     lipgloss.Style
	tabInactive   lipgloss.Style
	sideActive    lipgloss.Style
	sideInactive  lipgloss.Style
	green         lipgloss.Style
	red           lipgloss.Style
	muted         lipgloss.Style
	bright        lipgloss.Style
	accent        lipgloss.Style
	categoryStyle map[string]lipgloss.Style
}

type model struct {
	styles       *styles
	width        int
	height       int
	sidebarItems []string
	activeSide   int
	tabs         []string
	activeTab    int
	addFormOpen  bool
	zone         *zone.Manager
	zonePrefix   string
}

type account struct {
	Kind string
	Name string
	Val  string
	Pos  bool
}

type txn struct {
	Date string
	Desc string
	Cat  string
	Amt  string
	Pos  bool
}

type bar struct {
	Label string
	Val   string
	Pct   int
	Color color.Color
}

type alloc struct {
	Label string
	Pct   string
	Color color.Color
}

var accountsData = []account{
	{Kind: "CHCK", Name: "Chase Checking", Val: "$4,218.32", Pos: true},
	{Kind: "SAVE", Name: "Ally HYSA", Val: "$22,400.00", Pos: true},
	{Kind: "INV", Name: "Fidelity Roth IRA", Val: "$38,910.15", Pos: true},
	{Kind: "INV", Name: "Vanguard 401k", Val: "$36,321.53", Pos: true},
	{Kind: "CC", Name: "Chase Sapphire", Val: "-$1,204.18", Pos: false},
	{Kind: "LOAN", Name: "Student Loan", Val: "-$16,325.35", Pos: false},
}

var txnData = []txn{
	{Date: "03/20", Desc: "Whole Foods Market", Cat: "food", Amt: "-$87.43", Pos: false},
	{Date: "03/19", Desc: "Employer payroll", Cat: "income", Amt: "+$3,650.00", Pos: true},
	{Date: "03/18", Desc: "Netflix", Cat: "sub", Amt: "-$15.49", Pos: false},
	{Date: "03/18", Desc: "Uber", Cat: "transit", Amt: "-$22.10", Pos: false},
	{Date: "03/17", Desc: "Electric bill", Cat: "util", Amt: "-$94.00", Pos: false},
	{Date: "03/16", Desc: "CVS Pharmacy", Cat: "health", Amt: "-$31.88", Pos: false},
	{Date: "03/15", Desc: "Amazon", Cat: "shop", Amt: "-$64.20", Pos: false},
}

var spendBars = []bar{
	{Label: "housing", Val: "$1,400", Pct: 82, Color: lipgloss.Color("#58a6ff")},
	{Label: "food", Val: "$640", Pct: 38, Color: lipgloss.Color("#3fb950")},
	{Label: "transport", Val: "$380", Pct: 22, Color: lipgloss.Color("#f0883e")},
	{Label: "health", Val: "$200", Pct: 12, Color: lipgloss.Color("#f85149")},
	{Label: "subs", Val: "$130", Pct: 8, Color: lipgloss.Color("#bc8cff")},
	{Label: "other", Val: "$65", Pct: 4, Color: lipgloss.Color("#484f58")},
}

var allocData = []alloc{
	{Label: "Roth IRA", Pct: "51%", Color: lipgloss.Color("#bc8cff")},
	{Label: "401k", Pct: "33%", Color: lipgloss.Color("#58a6ff")},
	{Label: "cash", Pct: "16%", Color: lipgloss.Color("#3fb950")},
}

func newStyles(hasDarkBG bool) *styles {
	s := &styles{}
	ac := func(light, dark string) color.Color {
		return lipgloss.LightDark(hasDarkBG)(lipgloss.Color(light), lipgloss.Color(dark))
	}
	s.root = lipgloss.NewStyle().Background(ac("#f6f8fa", "#0f1117")).Foreground(ac("#24292f", "#c9d1d9"))
	s.titleBar = lipgloss.NewStyle().Background(ac("#d8dee4", "#1c2030")).Foreground(ac("#57606a", "#8b949e")).Padding(0, 1)
	s.sidebar = lipgloss.NewStyle().Background(ac("#eef2f6", "#161b22")).BorderRight(true).BorderForeground(ac("#d0d7de", "#30363d"))
	s.main = lipgloss.NewStyle().Background(ac("#f6f8fa", "#0f1117"))
	s.topbar = lipgloss.NewStyle().Background(ac("#eef2f6", "#161b22")).BorderBottom(true).BorderForeground(ac("#d0d7de", "#30363d")).Padding(0, 1)
	s.statusbar = lipgloss.NewStyle().Background(ac("#d8dee4", "#1c2030")).Foreground(ac("#57606a", "#8b949e")).BorderTop(true).BorderForeground(ac("#d0d7de", "#30363d")).Padding(0, 1)
	s.panel = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(ac("#d0d7de", "#21262d")).Padding(0, 1).Background(ac("#ffffff", "#0d1117"))
	s.panelTitle = lipgloss.NewStyle().Foreground(ac("#0969da", "#58a6ff"))
	s.tabActive = lipgloss.NewStyle().
		Foreground(ac("#24292f", "#c9d1d9")).
		Background(ac("#dde4ea", "#111827")).
		Underline(true).
		UnderlineSpaces(false).
		Padding(0, 1)
	s.tabInactive = lipgloss.NewStyle().Foreground(ac("#57606a", "#8b949e")).Padding(0, 1)
	s.sideActive = lipgloss.NewStyle().Foreground(ac("#0969da", "#58a6ff"))
	s.sideInactive = lipgloss.NewStyle().Foreground(ac("#57606a", "#8b949e"))
	s.green = lipgloss.NewStyle().Foreground(ac("#1a7f37", "#3fb950"))
	s.red = lipgloss.NewStyle().Foreground(ac("#cf222e", "#f85149"))
	s.muted = lipgloss.NewStyle().Foreground(ac("#57606a", "#8b949e"))
	s.bright = lipgloss.NewStyle().Foreground(ac("#24292f", "#c9d1d9"))
	s.accent = lipgloss.NewStyle().Foreground(ac("#0969da", "#58a6ff"))
	s.categoryStyle = map[string]lipgloss.Style{
		"food":    lipgloss.NewStyle().Foreground(ac("#1a7f37", "#3fb950")).Background(ac("#dff3e4", "#1f3a2a")).Padding(0, 1),
		"transit": lipgloss.NewStyle().Foreground(ac("#0969da", "#58a6ff")).Background(ac("#ddeeff", "#1a2a3f")).Padding(0, 1),
		"util":    lipgloss.NewStyle().Foreground(ac("#bc4c00", "#f0883e")).Background(ac("#fff0e5", "#2a1f1a")).Padding(0, 1),
		"income":  lipgloss.NewStyle().Foreground(ac("#1a7f37", "#3fb950")).Background(ac("#e7f8ec", "#1a2a1f")).Padding(0, 1),
		"sub":     lipgloss.NewStyle().Foreground(ac("#8250df", "#bc8cff")).Background(ac("#f1ebff", "#2a1a2a")).Padding(0, 1),
		"health":  lipgloss.NewStyle().Foreground(ac("#cf222e", "#f85149")).Background(ac("#ffe9e8", "#2a1a1a")).Padding(0, 1),
		"shop":    lipgloss.NewStyle().Foreground(ac("#9a6700", "#e3b341")).Background(ac("#fff8db", "#2a251a")).Padding(0, 1),
	}
	return s
}

func adaptiveColor(light, dark string) color.Color {
	return lipgloss.LightDark(lipgloss.HasDarkBackground(os.Stdin, os.Stdout))(lipgloss.Color(light), lipgloss.Color(dark))
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyPressMsg:
		switch keypress := msg.String(); keypress {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "right", "l", "n", "tab":
			m.activeTab = min(m.activeTab+1, len(m.tabs)-1)
			return m, nil
		case "left", "h", "p", "shift+tab":
			m.activeTab = max(m.activeTab-1, 0)
			return m, nil
		case "up", "k":
			m.activeSide = max(0, m.activeSide-1)
			return m, nil
		case "down", "j":
			m.activeSide = min(len(m.sidebarItems)-1, m.activeSide+1)
			return m, nil
		case "a":
			m.addFormOpen = true
			return m, nil
		case "esc":
			m.addFormOpen = false
			return m, nil
		}
	case tea.MouseClickMsg:
		if m.zone == nil || msg.Mouse().Button != tea.MouseLeft {
			return m, nil
		}
		for i := range m.tabs {
			zid := m.zonePrefix + "tab:" + strconv.Itoa(i)
			if z := m.zone.Get(zid); z != nil && z.InBounds(msg) {
				m.activeTab = i
				return m, nil
			}
		}
		for i := range m.sidebarItems {
			zid := m.zonePrefix + "side:" + strconv.Itoa(i)
			if z := m.zone.Get(zid); z != nil && z.InBounds(msg) {
				m.activeSide = i
				return m, nil
			}
		}
	}

	return m, nil
}

func (m model) View() tea.View {
	if m.styles == nil {
		return tea.NewView("")
	}
	if m.width <= 0 || m.height <= 0 {
		return tea.NewView("Loading...")
	}

	s := m.styles
	title := m.renderTitlebar()
	bodyHeight := max(8, m.height-3)
	layout := m.renderLayout(bodyHeight)
	out := lipgloss.JoinVertical(lipgloss.Left, title, layout)
	out = s.root.Width(m.width).Height(m.height).Render(out)
	if m.zone != nil {
		out = m.zone.Scan(out)
	}
	v := tea.NewView(out)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m model) renderTitlebar() string {
	s := m.styles
	dot := func(c color.Color) string {
		return lipgloss.NewStyle().Foreground(c).Render("●")
	}
	row := lipgloss.JoinHorizontal(
		lipgloss.Left,
		dot(lipgloss.Color("#ff5f57"))+" ",
		dot(lipgloss.Color("#febc2e"))+" ",
		dot(lipgloss.Color("#28c840"))+"  ",
		s.muted.Render("finctl - personal finance manager"),
	)
	return s.titleBar.Width(m.width).Render(row)
}

func (m model) renderLayout(h int) string {
	sideW := 5
	mainW := max(30, m.width-sideW)
	side := m.renderSidebar(sideW, h)
	main := m.renderMain(mainW, h)
	return lipgloss.JoinHorizontal(lipgloss.Top, side, main)
}

func (m model) renderSidebar(w, h int) string {
	s := m.styles
	var lines []string
	for i, it := range m.sidebarItems {
		style := s.sideInactive
		if i == m.activeSide {
			style = s.sideActive
		}
		cell := style.Width(w).Align(lipgloss.Center).Render(it)
		if m.zone != nil {
			cell = m.zone.Mark(m.zonePrefix+"side:"+strconv.Itoa(i), cell)
		}
		lines = append(lines, cell)
	}
	col := lipgloss.JoinVertical(lipgloss.Left, lines...)
	return s.sidebar.Width(w).Height(h).Render(col)
}

func (m model) renderMain(w, h int) string {
	s := m.styles
	top := m.renderTopbar(w)
	status := m.renderStatusbar(w)
	contentH := max(6, h-3)
	content := m.renderContent(w, contentH)
	return s.main.Width(w).Height(h).Render(lipgloss.JoinVertical(lipgloss.Left, top, content, status))
}

func (m model) renderTopbar(w int) string {
	s := m.styles
	var tabs []string
	for i, t := range m.tabs {
		cell := s.tabInactive.Render(t)
		if i == m.activeTab {
			cell = s.tabActive.Render(t)
		}
		if m.zone != nil {
			cell = m.zone.Mark(m.zonePrefix+"tab:"+strconv.Itoa(i), cell)
		}
		tabs = append(tabs, cell)
	}
	left := lipgloss.JoinHorizontal(lipgloss.Left, tabs...)
	right := s.green.Render("● live")
	row := lipgloss.JoinHorizontal(lipgloss.Left, left, strings.Repeat(" ", max(0, w-lipgloss.Width(left)-lipgloss.Width(right)-2)), right)
	return s.topbar.Width(w).Render(row)
}

func (m model) renderContent(w, h int) string {
	if m.activeTab != 0 {
		return m.styles.panel.Width(w - 2).Height(max(5, h-2)).Render(m.styles.panelTitle.Render("▸ "+m.tabs[m.activeTab]) + "\n\n" + m.styles.muted.Render("Mock content for this tab"))
	}

	net := m.renderNetWorthPanel(w - 2)
	colW := max(20, (w-2)/2)
	midH := max(8, min(14, h/2))
	accounts := m.renderAccountsPanel(colW-1, midH)
	txn := m.renderTxnPanel(w-colW-3, midH)
	mid := lipgloss.JoinHorizontal(lipgloss.Top, accounts, txn)
	charts := m.renderChartsPanel(w-2, max(8, h-lipgloss.Height(net)-lipgloss.Height(mid)-1))
	return lipgloss.JoinVertical(lipgloss.Left, net, mid, charts)
}

func (m model) renderNetWorthPanel(w int) string {
	s := m.styles
	spark := m.renderSparkline(max(20, w-8))
	body := strings.Join([]string{
		s.panelTitle.Render("▸ net worth"),
		"",
		s.green.Render("$84,320.47"),
		s.muted.Render("total across 6 accounts  ") + s.green.Render("↑ $1,240.22 this month (+1.5%)"),
		s.muted.Render("assets: ") + s.green.Render("$101,850.00") + "    " + s.muted.Render("liabilities: ") + s.red.Render("-$17,529.53"),
		s.muted.Render("savings rate: ") + s.bright.Render("22.4%") + "    " + s.muted.Render("this month spent: ") + lipgloss.NewStyle().Foreground(adaptiveColor("#bc4c00", "#f0883e")).Render("$2,814.60"),
		"",
		spark,
	}, "\n")
	return s.panel.Width(w).Render(body)
}

func (m model) renderAccountsPanel(w, h int) string {
	s := m.styles
	var rows []string
	rows = append(rows, s.panelTitle.Render("▸ accounts"))
	for _, a := range accountsData {
		kind := s.muted.Render(fmt.Sprintf("%-5s", a.Kind))
		name := s.bright.Render(a.Name)
		val := s.red.Render(a.Val)
		if a.Pos {
			val = s.green.Render(a.Val)
		}
		row := lipgloss.JoinHorizontal(lipgloss.Left, kind, " ", name, strings.Repeat(" ", max(0, w-lipgloss.Width(kind)-lipgloss.Width(name)-lipgloss.Width(val)-4)), val)
		rows = append(rows, row)
	}
	if len(rows) > h-1 {
		rows = rows[:h-1]
	}
	return s.panel.Width(w).Render(strings.Join(rows, "\n"))
}

func (m model) renderTxnPanel(w, h int) string {
	s := m.styles
	var rows []string
	rows = append(rows, s.panelTitle.Render("▸ recent transactions")+" "+s.muted.Render("[a] add"))
	if m.addFormOpen {
		rows = append(rows, s.accent.Render("date        2026-03-20█"))
		rows = append(rows, s.accent.Render("description "))
		rows = append(rows, s.accent.Render("amount      "))
		rows = append(rows, s.accent.Render("category    "))
		rows = append(rows, s.accent.Render("account     "))
		rows = append(rows, s.muted.Render("[enter] save  [esc] cancel"))
	}
	for _, t := range txnData {
		date := s.muted.Render(t.Date)
		desc := s.bright.Render(t.Desc)
		catStyle := s.categoryStyle[t.Cat]
		cat := catStyle.Render(t.Cat)
		amt := s.red.Render(t.Amt)
		if t.Pos {
			amt = s.green.Render(t.Amt)
		}
		row := lipgloss.JoinHorizontal(lipgloss.Left, date, " ", desc, " ", cat, strings.Repeat(" ", max(0, w-lipgloss.Width(date)-lipgloss.Width(desc)-lipgloss.Width(cat)-lipgloss.Width(amt)-6)), amt)
		rows = append(rows, row)
	}
	if len(rows) > h-1 {
		rows = rows[:h-1]
	}
	return s.panel.Width(w).Render(strings.Join(rows, "\n"))
}

func (m model) renderChartsPanel(w, h int) string {
	s := m.styles
	leftW := max(24, w/2)
	rightW := max(16, w-leftW-2)
	left := m.renderSpendingBars(leftW)
	right := m.renderAllocLegend(rightW)
	body := s.panelTitle.Render("▸ spending & allocation") + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	return s.panel.Width(w).Height(h).Render(body)
}

func (m model) renderSpendingBars(w int) string {
	s := m.styles
	var out []string
	out = append(out, s.muted.Render("monthly spending by category"))
	for _, b := range spendBars {
		label := s.muted.Width(10).Render(b.Label)
		trackW := max(8, w-24)
		fillW := max(1, trackW*b.Pct/100)
		fill := lipgloss.NewStyle().Foreground(b.Color).Render(strings.Repeat("█", fillW))
		rest := s.muted.Render(strings.Repeat("░", max(0, trackW-fillW)))
		val := s.muted.Width(8).Align(lipgloss.Right).Render(b.Val)
		out = append(out, label+" "+fill+rest+" "+val)
	}
	return strings.Join(out, "\n")
}

func (m model) renderAllocLegend(w int) string {
	s := m.styles
	var out []string
	out = append(out, s.muted.Render("portfolio allocation"))
	out = append(out, "")
	out = append(out, s.muted.Render("◔ donut view"))
	for _, a := range allocData {
		swatch := lipgloss.NewStyle().Foreground(a.Color).Render("■")
		line := swatch + " " + s.bright.Render(a.Label) + strings.Repeat(" ", max(0, w-lipgloss.Width(a.Label)-8)) + s.bright.Render(a.Pct)
		out = append(out, line)
	}
	out = append(out, "")
	out = append(out, s.muted.Render("total invested: $75,231.68"))
	return strings.Join(out, "\n")
}

func (m model) renderStatusbar(w int) string {
	s := m.styles
	items := []string{
		s.accent.Render("[a]") + " add txn",
		s.accent.Render("[/]") + " search",
		s.accent.Render("[t]") + " toggle period",
		s.accent.Render("[e]") + " export csv",
		s.accent.Render("[?]") + " help",
	}
	left := strings.Join(items, "   ")
	right := "march 2026 ▸ USD"
	row := left + strings.Repeat(" ", max(0, w-lipgloss.Width(left)-lipgloss.Width(right)-4)) + s.muted.Render(right)
	return s.statusbar.Width(w).Render(row)
}

func (m model) renderSparkline(w int) string {
	values := []int{61, 63, 60, 65, 67, 64, 68, 70, 69, 72, 75, 74, 76, 79, 78, 81, 80, 82, 84}
	if w <= 0 {
		return ""
	}
	barW := max(1, w/len(values))
	maxV := 1
	for _, v := range values {
		if v > maxV {
			maxV = v
		} else {
		}
	}
	blocks := "▁▂▃▄▅▆▇█"
	var out strings.Builder
	for i, v := range values {
		idx := (v * (len(blocks) - 1)) / maxV
		ch := string(blocks[idx])
		st := lipgloss.NewStyle().Foreground(adaptiveColor("#8fbf99", "#1f3a2a"))
		if i == len(values)-1 {
			st = st.Foreground(adaptiveColor("#1a7f37", "#3fb950"))
		}
		out.WriteString(st.Render(strings.Repeat(ch, barW)))
	}
	return out.String()
}

func main() {
	zm := zone.New()
	hasDarkBG := lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
	m := model{
		styles:       newStyles(hasDarkBG),
		sidebarItems: []string{"⊞", "≡", "◈", "∿", "⚙"},
		tabs:         []string{"dashboard", "transactions", "budgets", "reports"},
		zone:         zm,
		zonePrefix:   zm.NewPrefix(),
	}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
