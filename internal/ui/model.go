package ui

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/offluisangel/UFC/internal/dataset"
	"github.com/offluisangel/UFC/internal/export"
	"github.com/offluisangel/UFC/internal/model"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type view int

const (
	viewNext view = iota
	viewTonight
	viewCalendar
	viewCard
	viewResults
)

const numViews = 5

var viewNames = []string{"next", "tonight", "calendar", "card", "results"}

type Model struct {
	dataset model.Dataset
	current view
	cursor  int
	width   int
	height  int
	ready   bool
	err     error

	exportDir string
	notice    string
	noticeOK  bool
}

func New(ds model.Dataset, err error) Model {
	return Model{dataset: ds, err: err}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) goTo(v view) Model {
	if v != m.current {
		m.current = v
		m.cursor = 0
	}
	return m
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		return m, nil

	case tea.KeyMsg:
		m.notice = ""
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "1":
			m = m.goTo(viewNext)
		case "2":
			m = m.goTo(viewTonight)
		case "3":
			m = m.goTo(viewCalendar)
		case "4":
			m = m.goTo(viewCard)
		case "5":
			m = m.goTo(viewResults)
		case "right", "l", "tab":
			m = m.goTo((m.current + 1) % numViews)
		case "left", "h", "shift+tab":
			m = m.goTo((m.current + numViews - 1) % numViews)
		case "up", "k":
			m.cursor--
		case "down", "j":
			m.cursor++
		case "e":
			m.notice, m.noticeOK = m.exportNext()
		case "home", "g":
			m.cursor = 0
		case "end", "G":
			m.cursor = m.listLen() - 1
		}
		m.cursor = clampCursor(m.cursor, m.listLen())
	}
	return m, nil
}

func (m Model) exportNext() (msg string, ok bool) {
	e, has := dataset.Next(m.dataset)
	if !has {
		return "No upcoming event to export", false
	}
	path := filepath.Join(m.exportDir, export.Filename(e))
	if err := os.WriteFile(path, export.ICS(e, time.Now()), 0o644); err != nil {
		return "Failed to save .ics: " + err.Error(), false
	}
	return "Saved " + path, true
}

func (m Model) listLen() int {
	switch m.current {
	case viewNext, viewCard:
		e, ok := dataset.Next(m.dataset)
		if !ok {
			return 0
		}
		return len(e.Card)
	case viewCalendar:
		return len(dataset.Upcoming(m.dataset))
	case viewResults:
		return len(dataset.RecentResults(m.dataset, resultsLimit))
	default:
		return 0
	}
}

func clampCursor(cursor, n int) int {
	if n <= 0 {
		return 0
	}
	if cursor < 0 {
		return 0
	}
	if cursor >= n {
		return n - 1
	}
	return cursor
}

func (m Model) View() string {
	if !m.ready {
		return "Loading..."
	}
	if m.err != nil {
		return errorView(m.err)
	}

	width := m.width
	if width < 20 {
		width = 20
	}

	if width >= 80 && m.height >= 20 {
		return m.cornerView(width)
	}

	header := m.headerView(width)
	help := m.helpView()
	bodyHeight := m.bodyHeight(width)

	body := m.renderBody(width)

	if m.height >= minCardHeight {
		body = clampLines(body, bodyHeight)
	}
	body = withWatermark(body, width, bodyHeight)
	body = lipgloss.NewStyle().
		Width(width).
		MaxWidth(width).
		Height(bodyHeight).
		Render(body)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		"",
		body,
		"",
		help,
	)
}

func (m Model) renderBody(width int) string {
	var body string
	switch m.current {
	case viewNext:
		body = m.nextView(width)
	case viewTonight:
		body = m.tonightView(width)
	case viewCalendar:
		body = m.calendarView(width)
	case viewCard:
		body = m.cardView(width)
	case viewResults:
		body = m.resultsView(width)
	}

	return body
}

var (
	cornerLine = watermarkInk("#9F656A", "#68363E")
	cornerTrim = watermarkInk("#A73735", "#DB4943")
)

// cornerView shares the frame and wordmark across tabs. Panels still render
// with the available inner width, without reserving any rows for decoration.
func (m Model) cornerView(width int) string {
	inside := width - 4
	badge := styleBadge.Render("UFC") + " " + styleTitle.Render("fight nights")
	count := styleMuted.Render(fmt.Sprintf("%d upcoming events", len(dataset.Upcoming(m.dataset))))
	tabs := m.tabsRow(inside)
	nav := badge + "    " + tabs
	available := inside - lipgloss.Width(nav) - lipgloss.Width(count)
	header := []string{nav + repeat(" ", max(0, available)) + count}
	if available < 1 {
		// Keep tab names visible rather than abbreviating them to fit the frame.
		header = strings.Split(clampLines(m.headerView(inside), 2), "\n")
	}

	const frameRows = 5 // outer corners, two rules, and the footer
	budget := m.height - frameRows - len(header)
	content := m
	content.width = inside
	content.height = budget + 6 // the body renderer still budgets for its plain chrome
	var body string
	if m.current == viewNext && inside >= paperWide && m.height >= 22 {
		if e, ok := dataset.Next(m.dataset); ok {
			body = content.cornerNext(e, inside, budget)
		}
	}
	if body == "" {
		body = content.renderBody(inside)
	}
	body = withCornerMark(clampLines(body, budget), inside, budget)
	rows := []string{cornerRim(width, "╭", "╮")}
	for _, line := range header {
		rows = append(rows, cornerSides(line, inside))
	}
	rows = append(rows, cornerRim(width, "├", "┤"))
	lines := strings.Split(body, "\n")
	for i := range budget {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		rows = append(rows, cornerSides(line, inside))
	}
	rows = append(rows, cornerRim(width, "├", "┤"), cornerSides(clampLines(content.helpView(), 1), inside), cornerRim(width, "╰", "╯"))
	return strings.Join(rows, "\n")
}

func (m Model) cornerNext(e model.Event, width, budget int) string {
	left, right := paperWidths(width)
	cursor := clampCursor(m.cursor, len(e.Card))
	announcement, has := dataset.MainEvent(e)
	info := []string{
		styleTitle.Render(truncate(e.Name, right-4)),
		styleMuted.Render(truncate(eventMeta(e), right-4)),
	}
	if has {
		info = append(info, cornerFaceoff(announcement, right-4)...)
	}
	height := min(budget, max(len(e.Card)+4, max(10, len(info)+2)))
	list := cornerFightRows(e, cursor, left-4, height-2)
	return lipgloss.JoinHorizontal(lipgloss.Top,
		cornerPanel(left, height, "FIGHT CARD", announce(len(e.Card)), list), "   ",
		cornerPanel(right, height, "NEXT EVENT", countdown(daysUntil(e.Date)), info),
	)
}

func cornerSides(line string, inside int) string {
	return cornerLine.Render("│ ") + fillRow(line, inside, false) + cornerLine.Render(" │")
}

func cornerRim(width int, left, right string) string {
	if left == "├" {
		return cornerLine.Render(left + repeat("─", width-2) + right)
	}
	return cornerTrim.Render(left+"────") + cornerLine.Render(repeat("─", width-10)) + cornerTrim.Render("────"+right)
}

func cornerPanel(width, height int, label, summary string, content []string) string {
	start := cornerLine.Render("╭─") + cornerTrim.Render("▉ "+label+" ")
	end := styleMuted.Render(" "+summary+" ") + cornerLine.Render("─╮")
	top := start + cornerLine.Render(repeat("─", width-lipgloss.Width(start)-lipgloss.Width(end))) + end
	rows := []string{top}
	for i := 0; i < height-2; i++ {
		row := ""
		if i < len(content) {
			row = content[i]
		}
		rows = append(rows, cornerSides(row, width-4))
	}
	rows = append(rows, cornerLine.Render("╰"+repeat("─", width-2)+"╯"))
	return strings.Join(rows, "\n")
}

func cornerFightRows(e model.Event, cursor, width, height int) []string {
	if len(e.Card) == 0 {
		return []string{styleMuted.Render("Fight card not announced")}
	}
	start, end := window(len(e.Card), max(1, height-2), cursor)
	nameW, weightW := cardColumns(e, width)
	rows := make([]string, 0, end-start+2)
	for i := start; i < end; i++ {
		rows = append(rows, fightRow(e.Card[i], i, i == cursor, nameW, weightW, width))
	}
	position := lipgloss.NewStyle().MaxWidth(width).Render(cursorLine(cursor, len(e.Card), start, end))
	return append(rows, "", position)
}

func cornerFaceoff(f model.Fight, width int) []string {
	left, right := fighterNames(f.Fighters)
	budget := (width - 12) / 2
	duel := cornerTrim.Render("╺ ") + styleTitle.Render(pad(truncate(strings.ToUpper(left), budget), budget)) +
		cornerTrim.Render(" » VS « ") + styleTitle.Render(truncate(strings.ToUpper(right), budget)) + cornerTrim.Render(" ╸")
	if right == "" {
		duel = styleTitle.Render(truncate(left, width))
	}
	return []string{cornerLine.Render(repeat("─", width)), styleStar.Render("☆ ") + styleMainEventLabel.Render("MAIN EVENT"), "", duel, styleMuted.Render(truncate(f.WeightClass, width))}
}

func withCornerMark(body string, width, budget int) string {
	spare := budget - lipgloss.Height(body)
	if spare < 12 {
		return withWatermark(body, width, budget)
	}
	logo := strings.Trim(withWatermark("", width, spare-2), "\n")
	if logo == "" {
		return body
	}
	// Keep only the horizontal guides. No fence, diagonals, or texture at the sides.
	margin := width / 7
	rail := repeat(" ", margin) + cornerLine.Render(repeat("─", width-2*margin))
	blank := spare - lipgloss.Height(logo) - 3
	return body + "\n\n" + rail + repeat("\n", blank/2+1) + logo + repeat("\n", blank-blank/2+1) + rail
}

// The mark only borrows otherwise empty rows, never the list or the footer.
var watermarkPalette = [...]lipgloss.Style{
	watermarkInk("#AA443E", "#F0655B"),
	watermarkInk("#A13A35", "#E64E47"),
	watermarkInk("#962F2C", "#D93A36"),
	watermarkInk("#8C2828", "#C82E2E"),
	watermarkInk("#802425", "#B0252B"),
	watermarkInk("#742126", "#902128"),
	watermarkInk("#651D24", "#73202A"),
}

func watermarkInk(light, dark string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: light, Dark: dark})
}

type watermarkSize struct {
	width, height int
}

type watermarkFrame struct {
	watermarkSize
	rows []string
}

var watermarks = func() []watermarkFrame {
	sizes := [...]watermarkSize{{40, 7}, {60, 9}, {82, 12}, {102, 15}, {124, 18}}
	art := make([]watermarkFrame, 0, len(sizes))
	for _, size := range sizes {
		art = append(art, watermarkFrame{size, rasterWatermark(size)})
	}
	return art
}()

// Rasterize the lettering to a 2×4 dot matrix per terminal cell. A sparse
// offset impression gives the lettering depth without painting a background.
func rasterWatermark(size watermarkSize) []string {
	bits := [2][4]rune{{1, 2, 4, 64}, {8, 16, 32, 128}}
	rows := make([]string, size.height)
	for row := range rows {
		var line strings.Builder
		for col := range size.width {
			var mask rune
			for dx := range 2 {
				for dy := range 4 {
					px, py := col*2+dx, row*4+dy
					x := (float64(px) + .5) * 88 / float64(size.width*2)
					y := (float64(py) + .5) * 34 / float64(size.height*4)
					ink := watermarkLetter(x, y)
					if (ink && (px+2*py)%13 != 0) || (!ink && (px+py)%3 == 0 && watermarkLetter(x-3, y-4)) {
						mask |= bits[dx][dy]
					}
				}
			}
			if mask == 0 {
				line.WriteByte(' ')
			} else {
				line.WriteRune('⠀' + mask)
			}
		}
		rows[row] = line.String()
	}
	return rows
}

func watermarkLetter(x, y float64) bool {
	y -= 1.5
	if y < 0 || y >= 28 {
		return false
	}
	x -= 2 + (28-y)*.28 // forward slant
	switch {
	case x >= 0 && x < 22: // U: stems and chamfered bowl.
		clip := math.Max(0, y-23)
		return x >= clip && x < 22-clip && (x < 6 || x >= 16 || y >= 21)
	case x >= 26 && x < 47: // F: upper arm and shorter crossbar.
		return x < 32 || y < 6 || (y >= 10 && y < 16 && x < 44)
	case x >= 51 && x < 75: // C: beveled corners and open center.
		local := x - 51
		clip := math.Max(0, math.Max(5-y, y-23))
		return local >= clip && local < 24-clip && (local < 6 || y < 6 || y >= 22)
	default:
		return false
	}
}

func withWatermark(body string, width, bodyHeight int) string {
	if width < 48 {
		return body
	}
	bodyRows := lipgloss.Height(body)
	for i := len(watermarks) - 1; i >= 0; i-- {
		art := watermarks[i]
		spare := bodyHeight - bodyRows - art.height
		if spare < 2 || art.width > width*17/20 {
			continue
		}
		var mark strings.Builder
		mark.WriteString(body)
		mark.WriteString(strings.Repeat("\n", spare+1))
		padding := strings.Repeat(" ", (width-art.width)/2)
		for row, dots := range art.rows {
			if row > 0 {
				mark.WriteByte('\n')
			}
			mark.WriteString(padding)
			ink := min(len(watermarkPalette)-1, row*len(watermarkPalette)/art.height)
			mark.WriteString(watermarkPalette[ink].Render(strings.TrimRight(dots, " ")))
		}
		return mark.String()
	}
	return body
}

func (m Model) bodyHeight(width int) int {
	h := m.height - lipgloss.Height(m.headerView(width)) - lipgloss.Height(m.helpView()) - 2
	if h < 1 {
		return 1
	}
	return h
}

func clampLines(s string, maxLines int) string {
	if maxLines <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= maxLines {
		return s
	}
	return strings.Join(lines[:maxLines], "\n")
}

func (m Model) tabsRow(width int) string {
	build := func(compact bool) string {
		tabs := make([]string, 0, numViews)
		for i, n := range viewNames {
			num := strconv.Itoa(i + 1)
			switch {
			case view(i) == m.current:
				tabs = append(tabs, styleTabActive.Render(" "+num+" "+n+" "))
			case compact:
				tabs = append(tabs, " "+styleTabNum.Render(num)+" ")
			default:
				tabs = append(tabs, " "+styleTabNum.Render(num)+" "+styleTabIdle.Render(n)+" ")
			}
		}
		return strings.Join(tabs, "")
	}

	row := build(false)
	if lipgloss.Width(row) > width {
		row = build(true)
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(row)
}

func (m Model) headerView(width int) string {
	brand := styleBadge.Render("UFC") + " " + styleTitle.Render("fight nights")
	count := styleMuted.Render(fmt.Sprintf("%d upcoming events", len(dataset.Upcoming(m.dataset))))

	titleRow := brand
	if gap := width - lipgloss.Width(brand) - lipgloss.Width(count); gap >= 2 {
		titleRow = brand + strings.Repeat(" ", gap) + count
	}
	titleRow = lipgloss.NewStyle().MaxWidth(width).Render(titleRow)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		titleRow,
		m.tabsRow(width),
		rule(width),
	)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (m Model) helpView() string {
	sep := styleDim.Render("  |  ")
	hint := func(key, txt string) string {
		return styleHelpKey.Render(key) + styleHelpTxt.Render(" "+txt)
	}

	if m.notice != "" {
		mark := styleAccent.Render("! ")
		if m.noticeOK {
			mark = styleAccent.Render("✓ ")
		}
		return lipgloss.NewStyle().MaxWidth(m.helpWidth()).Render(mark + styleValue.Render(m.notice))
	}

	jump := hint("1-5", "go to view")
	switchTab := hint("←/→", "switch views")
	quit := hint("q", "quit")

	var move string
	switch m.current {
	case viewCard, viewNext:
		move = hint("↑/↓", "fights")
	case viewCalendar, viewResults:
		move = hint("↑/↓", "events")
	}

	var exportKey string
	switch m.current {
	case viewNext, viewTonight, viewCard:
		exportKey = hint("e", "export .ics")
	}

	candidates := [][]string{
		{jump, switchTab, move, exportKey, quit},
		{switchTab, move, exportKey, quit},
		{switchTab, move, quit},
		{switchTab, quit},
		{quit},
	}
	for _, c := range candidates {
		parts := make([]string, 0, len(c))
		for _, p := range c {
			if p != "" {
				parts = append(parts, p)
			}
		}
		line := strings.Join(parts, sep)
		if lipgloss.Width(line) <= m.helpWidth() {
			return line
		}
	}
	return quit
}

func (m Model) helpWidth() int {
	if m.width < 20 {
		return 20
	}
	return m.width
}

func repeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(s, n)
}

func field(label, value string) string {
	l := styleLabel.Render(pad(label, 12))
	v := styleValue.Render(value)
	return l + v
}

func pad(s string, n int) string {
	w := lipgloss.Width(s)
	if w >= n {
		return s
	}
	return s + repeat(" ", n-w)
}

func daysUntil(target time.Time) int {
	t := dataset.DateOnly(target)
	return int(t.Sub(dataset.Today()).Hours() / 24)
}

func pluralDays(n int) string {
	if n == 1 {
		return "1 day"
	}
	return fmt.Sprintf("%d days", n)
}

func countdown(days int) string {
	switch {
	case days <= 0:
		return "TODAY"
	case days == 1:
		return "TOMORROW"
	default:
		return fmt.Sprintf("IN %d DAYS", days)
	}
}

func announceLine(n int) string {
	if n == 1 {
		return "1 fight announced"
	}
	return fmt.Sprintf("%d fights announced", n)
}

func errorView(err error) string {
	return lipgloss.JoinVertical(
		lipgloss.Left,
		styleAccent.Render("ufc"),
		"",
		styleValue.Render(err.Error()),
		"",
		styleMuted.Render("q to quit"),
	)
}
