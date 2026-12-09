package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/offluisangel/UFC/internal/dataset"
	"github.com/offluisangel/UFC/internal/model"

	"github.com/charmbracelet/lipgloss"
)

var (
	monthShort = map[time.Month]string{
		time.January:   "Jan",
		time.February:  "Feb",
		time.March:     "Mar",
		time.April:     "Apr",
		time.May:       "May",
		time.June:      "Jun",
		time.July:      "Jul",
		time.August:    "Aug",
		time.September: "Sep",
		time.October:   "Oct",
		time.November:  "Nov",
		time.December:  "Dec",
	}

	monthLong = map[time.Month]string{
		time.January:   "January",
		time.February:  "February",
		time.March:     "March",
		time.April:     "April",
		time.May:       "May",
		time.June:      "June",
		time.July:      "July",
		time.August:    "August",
		time.September: "September",
		time.October:   "October",
		time.November:  "November",
		time.December:  "December",
	}

	weekdayShort = map[time.Weekday]string{
		time.Sunday:    "Sun",
		time.Monday:    "Mon",
		time.Tuesday:   "Tue",
		time.Wednesday: "Wed",
		time.Thursday:  "Thu",
		time.Friday:    "Fri",
		time.Saturday:  "Sat",
	}
)

const (
	cardFooter      = 2
	minCardHeight   = 15
	resultsLimit    = 20
	tonightFootnote = "dates shown in your local time"
)

func dateLong(t time.Time) string {
	return fmt.Sprintf("%s, %d %s %d", weekdayShort[t.Weekday()], t.Day(), monthShort[t.Month()], t.Year())
}

func dateShort(t time.Time) string {
	return fmt.Sprintf("%s, %d %s", weekdayShort[t.Weekday()], t.Day(), monthShort[t.Month()])
}

func monthYear(t time.Time) string {
	return fmt.Sprintf("%s %d", monthLong[t.Month()], t.Year())
}

func dayShort(t time.Time) string {
	return fmt.Sprintf("%02d %s", t.Day(), weekdayShort[t.Weekday()])
}

func (m Model) listRows(width, headerLines int) int {
	rows := m.bodyHeight(width) - headerLines - cardFooter
	if rows < 1 {
		return 1
	}
	return rows
}

func emptyState(title, hint string) string {
	return lipgloss.JoinVertical(
		lipgloss.Left,
		styleTitle.Render(title),
		"",
		styleMuted.Render(hint),
	)
}

const (
	paperWide         = 110
	paperDividerWidth = 3 // one cell of space on each side of the rule
)

func paperWidths(width int) (left, right int) {
	left = (width - paperDividerWidth) * 56 / 100
	return left, width - paperDividerWidth - left
}

func paperPanes(left, right string, leftWidth int) string {
	left = lipgloss.NewStyle().Width(leftWidth).MaxWidth(leftWidth).Render(left)
	height := max(lipgloss.Height(left), lipgloss.Height(right))
	divider := strings.TrimSuffix(strings.Repeat(" │ \n", height), "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top, left, styleRule.Render(divider), right)
}

// ---------------------------------------------------------------- next

func (m Model) nextView(width int) string {
	e, ok := dataset.Next(m.dataset)
	if !ok {
		return emptyState("No upcoming events", "Run: go run ./cmd/ufc-sync")
	}
	cursor := clampCursor(m.cursor, len(e.Card))
	if width >= paperWide {
		left, right := paperWidths(width)
		fight, has := dataset.MainEvent(e)
		detail := nextHeadline(e, fight, has, right)
		return paperPanes(m.fightList(e, left, cursor, nil), strings.Join(detail, "\n"), left)
	}
	fight, has := dataset.MainEvent(e)
	return m.fightList(e, width, cursor, nextHeadline(e, fight, has, width))
}

func nextHeadline(e model.Event, fight model.Fight, hasFight bool, width int) []string {
	lines := []string{
		headerLine("NEXT EVENT", countdown(daysUntil(e.Date)), width),
		styleTitle.Render(truncate(e.Name, width)),
	}
	if hasFight {
		lines = append(lines, fightHeadline(fight, width)...)
	}
	return append(lines, styleMuted.Render(truncate(eventMeta(e), width)))
}

// fightHeadline keeps the two names readable on the same terminal row, with
// the rest of the card flowing below the typographic face-off.
func fightHeadline(f model.Fight, width int) []string {
	label := ""
	if f.IsMainEvent {
		label = styleStar.Render("☆ ") + styleMainEventLabel.Render("MAIN EVENT")
	}
	left, right := fighterNames(f.Fighters)
	width = min(width, 112)
	budget := (width - 6) / 2
	rightName := truncate(right, budget)
	names := styleMainEventName.Render(pad(truncate(left, budget), budget)) +
		styleMainEventVS.Render("  vs  ") +
		repeat(" ", budget-lipgloss.Width(rightName)) + styleMainEventName.Render(rightName)
	if right == "" {
		names = styleMainEventName.Render(truncate(left, width))
	}
	lines := []string{rule(width)}
	if label != "" {
		lines = append(lines, label)
	}
	lines = append(lines, names)
	if f.WeightClass != "" {
		lines = append(lines, styleMuted.Render(truncate(f.WeightClass, width)))
	}
	return append(lines, rule(width))
}

func (m Model) fightList(e model.Event, width, cursor int, lines []string) string {
	total := len(e.Card)
	lines = append(lines, headerLine("FIGHT CARD", announce(total), width))
	if total == 0 {
		return strings.Join(append(lines, styleMuted.Render("Fight card not announced")), "\n")
	}
	if m.height >= minCardHeight && len(lines)+3 > m.bodyHeight(width) {
		// Preserve the list, the highlighted row, and its position on short terminals.
		lines = []string{lines[0], lines[len(lines)-1]}
	}
	nameW, weightW := cardColumns(e, width)
	start, end := window(total, m.listRows(width, len(lines)), cursor)
	for i := start; i < end; i++ {
		lines = append(lines, fightRow(e.Card[i], i, i == cursor, nameW, weightW, width))
	}
	return strings.Join(append(lines, "", cursorLine(cursor, total, start, end)), "\n")
}

// ---------------------------------------------------------------- tonight

func (m Model) tonightView(width int) string {
	if width >= paperWide {
		left, right := paperWidths(width)
		if e, ok := dataset.Tonight(m.dataset); ok && len(e.Card) > 0 {
			lines := []string{sectionHeader("FIGHT CARD", announce(len(e.Card)), right)}
			nameW, weightW := cardColumns(e, right)
			room := max(1, m.bodyHeight(width)-2)
			shown := min(len(e.Card), room)
			if shown < len(e.Card) && room > 1 {
				shown--
			}
			for i := 0; i < shown; i++ {
				lines = append(lines, fightRow(e.Card[i], i, false, nameW, weightW, right))
			}
			if shown < len(e.Card) && room > 1 {
				lines = append(lines, styleMuted.Render(fmt.Sprintf("+ %d more fights", len(e.Card)-shown)))
			}
			return paperPanes(m.tonightSummary(left), strings.Join(lines, "\n"), left)
		}
		if _, ok := dataset.Tonight(m.dataset); !ok {
			events := dataset.Upcoming(m.dataset)
			if len(events) > 0 {
				lines := []string{sectionHeader("UPCOMING EVENTS", "", right)}
				for _, e := range events[:min(len(events), max(1, m.bodyHeight(width)-2))] {
					date := pad(dateShort(e.Date), resultDateW)
					lines = append(lines, styleMuted.Render(date)+"  "+styleValue.Render(truncate(e.Name, right-resultDateW-2)))
				}
				return paperPanes(m.tonightSummary(left), strings.Join(lines, "\n"), left)
			}
		}
	}
	return m.tonightSummary(width)
}

func (m Model) tonightSummary(width int) string {
	lines := []string{
		sectionHeader("TONIGHT", "LOCAL TIME", width),
		"",
	}

	if e, ok := dataset.Tonight(m.dataset); ok {
		lines = append(lines,
			styleBadge.Render("FIGHTS TONIGHT"),
			"",
			styleTitle.Render(truncate(e.Name, width)),
			styleMuted.Render(truncate(e.Location, width)),
		)
		if main, has := dataset.MainEvent(e); has {
			lines = append(lines, fightHeadline(main, width)...)
		}
	} else {
		lines = append(lines, styleTitle.Render("No fights tonight"), "")
		if next, has := dataset.Next(m.dataset); has {
			lines = append(lines,
				styleAccent.Render(countdown(daysUntil(next.Date))),
				"",
				field("next", truncate(next.Name, max(1, width-12))),
				field("when", truncate(fmt.Sprintf("%s  (in %s)", dateShort(next.Date), pluralDays(daysUntil(next.Date))), max(1, width-12))),
			)
			if next.Location != "" {
				lines = append(lines, styleMuted.Render(truncate(next.Location, width)))
			}
			if main, has := dataset.MainEvent(next); has {
				lines = append(lines, fightHeadline(main, width)...)
			}
		}
	}

	lines = append(lines, "", styleDim.Render(tonightFootnote))

	return lipgloss.NewStyle().Width(width).Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

// ------------------------------------------------------------- calendar

const calendarHeader = 3

func (m Model) calendarView(width int) string {
	up := dataset.Upcoming(m.dataset)
	if len(up) == 0 {
		return emptyState("No upcoming events", "Run: go run ./cmd/ufc-sync")
	}
	cursor := clampCursor(m.cursor, len(up))

	var (
		lines      []string
		cursorLine int
		lastMonth  string
	)
	for i, e := range up {
		if month := monthYear(e.Date); month != lastMonth {
			if lastMonth != "" {
				lines = append(lines, "")
			}
			lines = append(lines, styleAccent.Render(strings.ToUpper(month)))
			lastMonth = month
		}
		if i == cursor {
			cursorLine = len(lines)
		}
		lines = append(lines, calendarRow(e, i == cursor, width))
	}

	start, end := 0, len(lines)
	if m.height >= minCardHeight {
		metaRows := 0
		if up[cursor].Location != "" {
			metaRows = 1
		}
		start, end = window(len(lines), m.listRows(width, calendarHeader+metaRows), cursorLine)
	}

	out := []string{sectionHeader("CALENDAR", "UPCOMING EVENTS", width), ""}
	out = append(out, lines[start:end]...)
	if up[cursor].Location != "" {
		out = append(out, styleMuted.Render(truncate(up[cursor].Location, width)))
	}
	out = append(out, "", positionLine("evento", cursor, len(up), 0, len(up), len(up)))

	return lipgloss.NewStyle().Width(width).Render(lipgloss.JoinVertical(lipgloss.Left, out...))
}

func calendarRow(e model.Event, selected bool, width int) string {
	const (
		prefixW = 2 + 6 + 2
		countW  = 13
	)

	count := "No card"
	if n := len(e.Card); n > 0 {
		count = announce(n)
	}

	nameW := max(8, width-prefixW-countW-2)

	nameStyle := styleValue
	if selected {
		nameStyle = styleMainEventName
	}

	line := cursorMarker(selected) +
		cell(styleLabel, dayShort(e.Date), selected) + spaces(2, selected) +
		cell(nameStyle, pad(truncate(e.Name, nameW), nameW), selected) + spaces(2, selected)
	line += cell(styleDim, repeat(" ", max(0, countW-lipgloss.Width(count)))+count, selected)

	return fillRow(line, width, selected)
}

func announce(n int) string {
	if n == 1 {
		return "1 fight"
	}
	return fmt.Sprintf("%d fights", n)
}

// -------------------------------------------------------------- fight card

func window(total, slots, cursor int) (int, int) {
	if total <= 0 || slots <= 0 {
		return 0, 0
	}
	if slots >= total {
		return 0, total
	}

	start := clampCursor(cursor, total) - slots + 1
	if start > total-slots {
		start = total - slots
	}
	if start < 0 {
		start = 0
	}
	return start, start + slots
}

func cardColumns(e model.Event, width int) (nameW, weightW int) {
	for _, f := range e.Card {
		if w := lipgloss.Width(f.WeightClass); w > weightW {
			weightW = w
		}
	}

	if weightW > 20 {
		weightW = 20
	}

	const fixed = 14 // marker + star + number + gaps + " vs "
	avail := width - fixed - weightW
	if avail < 16 {
		return 8, weightW
	}

	maxName := 0
	for _, f := range e.Card {
		for _, name := range f.Fighters {
			if w := lipgloss.Width(name); w > maxName {
				maxName = w
			}
		}
	}

	desired := min(max(maxName, 12), 22)
	nameW = desired
	if avail/2 < desired {
		nameW = avail / 2
	}
	return max(nameW, 8), weightW
}

func cursorMarker(selected bool) string {
	if selected {
		return cell(styleCursor, "▸ ", true)
	}
	return "  "
}

func fightRow(f model.Fight, idx int, selected bool, nameW, weightW, width int) string {
	left, right := fighterNames(f.Fighters)

	nameStyle := styleValue
	if selected {
		nameStyle = styleMainEventName
	}

	star := spaces(2, selected)
	if f.IsMainEvent {
		star = cell(styleStar, "☆ ", selected)
	}

	line := cursorMarker(selected) + star +
		cell(styleDim, fmt.Sprintf("%2d", idx+1), selected) + spaces(2, selected) +
		cell(nameStyle, pad(truncate(left, nameW), nameW), selected) +
		cell(styleMainEventVS, " vs ", selected) +
		cell(nameStyle, pad(truncate(right, nameW), nameW), selected)
	if weightW > 0 {
		line += spaces(2, selected) + cell(styleLabel, pad(truncate(f.WeightClass, weightW), weightW), selected)
	}

	return fillRow(line, width, selected)
}

func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= n {
		return s
	}
	if n == 1 {
		return "…"
	}

	var b strings.Builder
	b.Grow(n * 2)
	w := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if w+rw > n-1 {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	return b.String() + "…"
}

func eventMeta(e model.Event) string {
	if e.Location == "" {
		return dateLong(e.Date)
	}
	return dateLong(e.Date) + "  -  " + e.Location
}

func (m Model) cardView(width int) string {
	e, ok := dataset.Next(m.dataset)
	if !ok {
		return emptyState("No upcoming events", "Run: go run ./cmd/ufc-sync")
	}
	if len(e.Card) == 0 {
		return emptyState(e.Name, "Fight card not announced")
	}

	cursor := clampCursor(m.cursor, len(e.Card))
	if width >= paperWide {
		left, right := paperWidths(width)
		return paperPanes(m.fightList(e, left, cursor, nil), strings.Join(cardHeadline(e, cursor, right), "\n"), left)
	}
	return m.fightList(e, width, cursor, cardHeadline(e, cursor, width))
}

func cardHeadline(e model.Event, cursor, width int) []string {
	lines := []string{styleTitle.Render(truncate(e.Name, width))}
	lines = append(lines, fightHeadline(e.Card[cursor], width)...)
	return append(lines, styleMuted.Render(truncate(eventMeta(e), width)))
}

// ------------------------------------------------------------- results

const resultDateW = 11

func (m Model) resultsView(width int) string {
	events := dataset.RecentResults(m.dataset, resultsLimit)
	if len(events) == 0 {
		return emptyState("No results", "Run: go run ./cmd/ufc-sync")
	}

	cursor := clampCursor(m.cursor, len(events))
	selected := events[cursor]
	if width >= paperWide {
		left, right := paperWidths(width)
		height := m.bodyHeight(width)
		detail := resultHeadline(selected, right)
		detail = append(detail, styleMuted.Render(truncate(eventMeta(selected), right)))
		if room := height - len(detail); room > 0 {
			detail = append(detail, resultCardLines(selected, right, room)...)
		}
		return paperPanes(resultArchive(events, cursor, left, height, nil), strings.Join(detail, "\n"), left)
	}
	return resultArchive(events, cursor, width, m.bodyHeight(width), resultHeadline(selected, width))
}

func resultHeadline(e model.Event, width int) []string {
	lines := []string{styleTitle.Render(truncate(e.Name, width))}
	if f, ok := dataset.MainEvent(e); ok {
		lines = append(lines, fightResultLine(f, width))
	}
	return lines
}

func resultArchive(events []model.Event, cursor, width, height int, lines []string) string {
	lines = append(lines, sectionHeader("RESULTS", "NEWEST FIRST", width))
	// sectionHeader contributes two rows, and the footer needs two more.
	start, end := window(len(events), max(1, height-len(lines)-3), cursor)
	for i := start; i < end; i++ {
		lines = append(lines, resultRow(events[i], i == cursor, width))
	}
	return strings.Join(append(lines, "", resultCursorLine(cursor, len(events), start, end)), "\n")
}

func resultRow(e model.Event, selected bool, width int) string {
	prefixW := 2 + resultDateW + 2
	detail := headlineResult(e)

	nameW := width - prefixW
	if detail != "" {
		nameW -= lipgloss.Width(detail) + 2
	}
	nameW = max(12, nameW)

	nameStyle := styleValue
	if selected {
		nameStyle = styleMainEventName
	}

	line := cursorMarker(selected) +
		cell(styleMuted, pad(dateShort(e.Date), resultDateW), selected) + spaces(2, selected) +
		cell(nameStyle, pad(truncate(e.Name, nameW), nameW), selected)
	if detail != "" {
		line += spaces(2, selected) + cell(styleAccent, detail, selected)
	}

	return fillRow(line, width, selected)
}

func resultCardLines(e model.Event, width, room int) []string {
	if len(e.Card) == 0 {
		return []string{styleMuted.Render("No card data available")}
	}
	mainIndex := -1
	for i, f := range e.Card {
		if f.IsMainEvent {
			mainIndex = i
			break
		}
	}
	total := len(e.Card)
	if mainIndex >= 0 {
		total-- // already visible in the headline above the archive
	}
	rows := make([]string, 0, min(total, room))
	for i, f := range e.Card {
		if i == mainIndex {
			continue
		}
		if len(rows) == room-1 && total > room {
			rows = append(rows, styleDim.Render(fmt.Sprintf("+ %d more fights", total-len(rows))))
			break
		}
		rows = append(rows, fightResultLine(f, width))
	}
	return rows
}

func fightResultLine(f model.Fight, width int) string {
	left, right := fighterNames(f.Fighters)
	outcome := fightOutcome(f)

	star := "  "
	if f.IsMainEvent {
		star = styleStar.Render("☆ ")
	}

	leftSt, rightSt := styleValue, styleValue
	sep := " vs "
	switch {
	case f.Winner != "" && f.Winner == left:
		leftSt, rightSt, sep = styleMainEventName, styleMuted, " def. "
	case f.Winner != "" && f.Winner == right:
		left, right = right, left
		leftSt, rightSt, sep = styleMainEventName, styleMuted, " def. "
	}

	budget := width - 2 - lipgloss.Width(sep)
	if outcome != "" {
		budget -= lipgloss.Width(outcome) + 2
	}
	left, right = fitPair(left, right, budget)

	names := leftSt.Render(left) + styleDim.Render(sep) + rightSt.Render(right)
	line := star + names
	if outcome != "" {
		gap := max(2, width-lipgloss.Width(line)-lipgloss.Width(outcome))
		line += strings.Repeat(" ", gap) + styleAccent.Render(outcome)
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(line)
}

func fitPair(a, b string, budget int) (string, string) {
	budget = max(2, budget)
	wa, wb := lipgloss.Width(a), lipgloss.Width(b)
	if wa+wb <= budget {
		return a, b
	}
	half := budget / 2
	switch {
	case wa <= half:
		return a, truncate(b, budget-wa)
	case wb <= budget-half:
		return truncate(a, budget-wb), b
	default:
		return truncate(a, half), truncate(b, budget-half)
	}
}

func headlineResult(e model.Event) string {
	f, ok := dataset.MainEvent(e)
	if !ok {
		return ""
	}
	return fightOutcome(f)
}

func positionLine(noun string, cursor, total, start, end, shown int) string {
	pos := fmt.Sprintf("%s %d of %d", noun, cursor+1, total)
	if start > 0 || end < shown {
		pos += fmt.Sprintf("   showing %d-%d", start+1, end)
	}
	if total > 1 {
		pos += "   ↑/↓ move"
	}
	return styleMuted.Render(pos)
}

func resultCursorLine(cursor, total, start, end int) string {
	return positionLine("event", cursor, total, start, end, total)
}

func cursorLine(cursor, total, start, end int) string {
	return positionLine("fight", cursor, total, start, end, total)
}
