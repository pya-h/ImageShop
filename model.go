package main

import (
	"fmt"
	"image"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type mode int

const (
	modeNormal mode = iota
	modeOpen
	modeSave
	modeCrop
	modeResize
	modeHelp
	modeCloseImg
	modeQuit
)

type msgKind int

const (
	msgInfo msgKind = iota
	msgOK
	msgErr
)

const maxHistory = 24

var (
	appStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	dimStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	okStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("78"))
	errStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("204"))
	warnStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	keyStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99"))
	boxStyle  = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 3)
)

const hintsText = "m:mirror  g:grey  b:sepia  i:invert  r/R:rotate  c:crop  z:resize  u:undo  U:reset  o:open  s:save  x:close  ?:help  q:quit"

type model struct {
	img     *image.RGBA
	orig    *image.RGBA
	path    string
	history []*image.RGBA

	termW, termH int
	preview      *preview
	mode         mode
	prompt       textinput.Model

	msg     string
	msgKind msgKind
}

func newModel() model {
	return model{preview: newPreview()}
}

func (m model) Init() tea.Cmd { return nil }

func (m *model) setImage(img *image.RGBA, path string) {
	m.img = img
	m.orig = img
	m.path = path
	m.history = nil
}

func (m *model) dirty() bool {
	return m.img != nil && (len(m.history) > 0 || m.img != m.orig)
}

func (m *model) setStatus(kind msgKind, format string, a ...any) {
	m.msg = fmt.Sprintf(format, a...)
	m.msgKind = kind
}

// applyEdit snapshots full frames so undo never needs inverse operations.
func (m *model) applyEdit(next *image.RGBA, format string, a ...any) {
	m.history = append(m.history, m.img)
	if len(m.history) > maxHistory {
		copy(m.history, m.history[1:])
		m.history = m.history[:maxHistory]
	}
	m.img = next
	m.setStatus(msgOK, format, a...)
}

func (m *model) startPrompt(md mode, prompt, placeholder, value string) {
	ti := textinput.New()
	ti.Prompt = prompt
	ti.Placeholder = placeholder
	ti.SetValue(value)
	if m.img != nil {
		ti.Width = max(10, m.termW-12)
	} else { // in welcome section there is a blue border we don't want to mess with it.
		ti.Width = max(10, m.termW/2)
	}
	ti.Focus()
	m.prompt = ti
	m.mode = md
	m.msg = ""
}

func (m *model) startAreYouSurePrompt(md mode, prompt string) {
	m.startPrompt(md, prompt, "y to close, anything else to cancel...", "")
}

func (m *model) handleAreYouSurePrompt(value string, onYes func() tea.Cmd) (tea.Model, tea.Cmd) {
	m.mode = modeNormal
	if strings.ToLower(value) == "y" {
		return m, onYes()
	}
	return m, nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termW, m.termH = msg.Width, msg.Height
		m.prompt.Width = max(10, m.termW-12)
		return m, nil

	case tea.KeyMsg:
		if m.mode == modeHelp {
			m.mode = modeNormal
			return m, nil
		}
		if m.mode != modeNormal {
			return m.updatePrompt(msg)
		}
		return m.updateNormal(msg)
	}
	return m, nil
}

func (m model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	}
	if len(msg.Runes) == 0 {
		return m, nil
	}

	switch string(msg.Runes) {
	case "q":
		m.startAreYouSurePrompt(modeQuit, "quit? ▸ ")

	case "?":
		m.mode = modeHelp

	case "o":
		m.startPrompt(modeOpen, "open ▸ ", "path to image…", "")

	case "s":
		if m.img == nil {
			m.setStatus(msgInfo, "nothing to save — press o to open an image first")
			return m, nil
		}
		m.startPrompt(modeSave, "save ▸ ", "output path…", defaultSavePath(m.path))

	case "m":
		if m.img != nil {
			m.applyEdit(mirrorH(m.img), "mirrored horizontally")
		}

	case "g":
		if m.img != nil {
			m.applyEdit(toGrayscale(m.img), "converted to greyscale")
		}

	case "b":
		if m.img != nil {
			m.applyEdit(toSepia(m.img), "applied sepia tone")
		}

	case "i":
		if m.img != nil {
			m.applyEdit(toInverted(m.img), "inverted colours")
		}

	case "r":
		if m.img != nil {
			m.applyEdit(rotate(m.img, true), "rotated 90° clockwise")
		}

	case "R":
		if m.img != nil {
			m.applyEdit(rotate(m.img, false), "rotated 90° counter-clockwise")
		}

	case "u":
		if m.img == nil {
			m.setStatus(msgInfo, "no image loaded")
			return m, nil
		}
		if len(m.history) == 0 {
			m.setStatus(msgInfo, "nothing to undo")
		} else {
			m.img = m.history[len(m.history)-1]
			m.history = m.history[:len(m.history)-1]
			m.setStatus(msgOK, "undid last edit")
		}

	case "U":
		if m.img == nil {
			m.setStatus(msgInfo, "no image loaded")
			return m, nil
		}
		if m.img == m.orig && len(m.history) == 0 {
			m.setStatus(msgInfo, "already at the original")
		} else {
			m.img = m.orig
			m.history = nil
			m.setStatus(msgOK, "reverted to original")
		}

	case "c":
		if m.img == nil {
			m.setStatus(msgInfo, "no image loaded")
			return m, nil
		}
		b := m.img.Bounds()
		m.startPrompt(modeCrop, "cut ▸ ",
			fmt.Sprintf("left,top,right,bottom in px to cut (image is %d×%d)…", b.Dx(), b.Dy()), "")

	case "z":
		if m.img == nil {
			m.setStatus(msgInfo, "no image loaded")
			return m, nil
		}
		m.startPrompt(modeResize, "size ▸ ", "width,height in px…", "")
	case "x":
		m.startAreYouSurePrompt(modeCloseImg, "close image? ▸ ")
	}

	return m, nil
}

func (m model) updatePrompt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc, tea.KeyCtrlC:
		m.mode = modeNormal
		m.setStatus(msgInfo, "cancelled")
		return m, nil
	}

	var cmd tea.Cmd
	m.prompt, cmd = m.prompt.Update(msg)
	if msg.Type == tea.KeyEnter {
		return m.submitPrompt()
	}
	return m, cmd
}

func (m model) submitPrompt() (tea.Model, tea.Cmd) {
	value := strings.TrimSpace(m.prompt.Value())

	switch m.mode {
	case modeOpen:
		if value == "" {
			m.setStatus(msgErr, "no path given")
			return m, nil
		}
		img, err := loadImage(value)
		if err != nil {
			m.setStatus(msgErr, "%v", err)
			return m, nil
		}
		m.setImage(img, value)
		b := img.Bounds()
		m.setStatus(msgOK, "opened %s (%d×%d)", filepath.Base(value), b.Dx(), b.Dy())
		m.mode = modeNormal

	case modeSave:
		if m.img == nil {
			m.setStatus(msgErr, "no image loaded")
			m.mode = modeNormal
			return m, nil
		}
		if value == "" {
			m.setStatus(msgErr, "no path given")
			return m, nil
		}
		if err := saveImage(value, m.img); err != nil {
			m.setStatus(msgErr, "%v", err)
			return m, nil
		}
		m.setStatus(msgOK, "saved %s", value)
		m.mode = modeNormal

	case modeCrop:
		if m.img == nil {
			m.mode = modeNormal
			return m, nil
		}
		vals, err := parseNumbers(value, 4)
		if err != nil {
			m.setStatus(msgErr, "%v", err)
			return m, nil
		}
		left, top, right, bottom := vals[0], vals[1], vals[2], vals[3]
		next, err := cropEdges(m.img, left, top, right, bottom)
		if err != nil {
			m.setStatus(msgErr, "%v", err)
			return m, nil
		}
		nb := next.Bounds()
		m.applyEdit(next, "cropped to %d×%d (cut %d,%d,%d,%d)",
			nb.Dx(), nb.Dy(), left, top, right, bottom)
		m.mode = modeNormal

	case modeResize:
		if m.img == nil {
			m.mode = modeNormal
			return m, nil
		}
		vals, err := parseNumbers(value, 2)
		if err != nil {
			m.setStatus(msgErr, "%v", err)
			return m, nil
		}
		w, h := vals[0], vals[1]
		next, err := resizeImage(m.img, w, h)
		if err != nil {
			m.setStatus(msgErr, "%v", err)
			return m, nil
		}
		m.applyEdit(next, "resized to %d×%d", w, h)
		m.mode = modeNormal
	case modeCloseImg:
		return m.handleAreYouSurePrompt(value, func() tea.Cmd {
			m.img = nil
			return nil
		})
	case modeQuit:
		return m.handleAreYouSurePrompt(value, func() tea.Cmd { return tea.Quit })
	}
	return m, nil
}

func parseNumbers(s string, n int) ([]int, error) {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\t'
	})
	if len(fields) != n {
		return nil, fmt.Errorf("need %d numbers separated by commas, got %d", n, len(fields))
	}
	vals := make([]int, n)
	for i, f := range fields {
		v, err := strconv.Atoi(f)
		if err != nil {
			return nil, fmt.Errorf("%q is not a number", f)
		}
		vals[i] = v
	}
	return vals, nil
}

func defaultSavePath(path string) string {
	if path == "" {
		return "edited.png"
	}
	ext := filepath.Ext(path)
	return strings.TrimSuffix(path, ext) + ".edited" + ext
}

func (m model) View() string {
	if m.termW <= 0 || m.termH <= 0 {
		return "starting…"
	}
	if m.mode == modeHelp {
		return m.helpView()
	}
	if m.img == nil {
		return m.welcomeView()
	}

	title := m.titleBar()
	bottom := m.bottomBar(true)

	availW := m.termW - 2
	// leave room for title, status and hints lines.
	availH := m.termH - 3
	if availW < 8 || availH < 2 {
		return title + "\n" + bottom
	}

	art, cols, rows := m.preview.render(m.img, availW, availH)
	leftPad := strings.Repeat(" ", max(0, (availW-cols)/2))
	topPad := strings.Repeat("\n", max(0, (availH-rows)/2))
	if leftPad != "" {
		lines := strings.Split(art, "\n")
		for i := range lines {
			if lines[i] != "" {
				lines[i] = leftPad + lines[i]
			}
		}
		art = strings.Join(lines, "\n")
	}
	return title + "\n" + topPad + art + "\n" + bottom
}

func (m model) titleBar() string {
	parts := []string{appStyle.Render(" imgshop ")}
	if m.path != "" {
		parts = append(parts, dimStyle.Render(m.path))
	}
	if m.img != nil {
		b := m.img.Bounds()
		parts = append(parts, dimStyle.Render(fmt.Sprintf("%d×%d", b.Dx(), b.Dy())))
	}
	if m.dirty() {
		parts = append(parts, warnStyle.Render("● edited"))
	}
	line := strings.Join(parts, dimStyle.Render(" · "))
	return lipgloss.NewStyle().MaxWidth(m.termW).Render(line)
}

func (m model) bottomBar(showHint bool) string {
	var status string
	switch {
	case m.mode != modeNormal:
		status = m.prompt.View()
	case m.msg != "":
		switch m.msgKind {
		case msgErr:
			status = errStyle.Render("✗ " + m.msg)
		case msgOK:
			status = okStyle.Render("✔ " + m.msg)
		default:
			status = dimStyle.Render("• " + m.msg)
		}
	}
	if !showHint {
		return status
	}
	hints := lipgloss.NewStyle().MaxWidth(m.termW).Render(dimStyle.Render(hintsText))
	return status + "\n" + hints
}

func (m model) welcomeView() string {
	body := appStyle.Render("imgshop") + "\n\n" +
		dimStyle.Render("no image loaded") + "\n\n" +
		"  " + keyStyle.Render("o") + "  open an image\n" +
		"  " + keyStyle.Render("q") + "  quit\n\n" +
		dimStyle.Render("tip: you can also start with  imgshop <file>\n"+m.bottomBar(false))
	return lipgloss.Place(m.termW, m.termH, lipgloss.Center, lipgloss.Center,
		boxStyle.Render(body))
}

func (m model) helpView() string {
	rows := [][2]string{
		{"o", "open an image (png, jpg, gif, bmp, tiff, webp)"},
		{"s", "save the current image"},
		{"m", "mirror — flip horizontally"},
		{"g", "greyscale"},
		{"b", "sepia — brown it"},
		{"i", "invert colours"},
		{"r", "rotate 90° clockwise"},
		{"R", "rotate 90° counter-clockwise"},
		{"c", "crop — you type how many px to cut from left,top,right,bottom"},
		{"z", "resize — you type the target width,height"},
		{"u", "undo the last edit"},
		{"U", "revert to the original image"},
		{"?", "toggle this help"},
		{"x", "close the image"},
		{"q", "quit  (also ctrl+c)"},
	}
	var sb strings.Builder
	for _, r := range rows {
		sb.WriteString(keyStyle.Render(fmt.Sprintf(" %-3s", r[0])) + "   " + r[1] + "\n")
	}
	body := appStyle.Render(" imgshop help ") + "\n\n" + sb.String() +
		"\n" + dimStyle.Render("press any key to close")
	return lipgloss.Place(m.termW, m.termH, lipgloss.Center, lipgloss.Center,
		boxStyle.Render(body))
}
