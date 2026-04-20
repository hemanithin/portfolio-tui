package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	
	"github.com/hemanithin/tui-portfolio/data"
)

// Styles
var (
	// Catppuccin Mocha Palette
	mochaBase      = lipgloss.Color("#1e1e2e")
	mochaText      = lipgloss.Color("#cdd6f4")
	mochaMauve     = lipgloss.Color("#cba6f7")
	mochaGreen     = lipgloss.Color("#a6e3a1")
	mochaSapphire  = lipgloss.Color("#74c7ec")
	mochaOverlay0  = lipgloss.Color("#6c7086")

	subtle    = mochaOverlay0
	highlight = mochaMauve
	special   = mochaGreen
	info      = mochaSapphire

	listHeader = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(subtle).
			MarginRight(2).
			Render

	listItem = lipgloss.NewStyle().PaddingLeft(2).Render

	checkMark = lipgloss.NewStyle().SetString("✓").
			Foreground(special).
			PaddingRight(1).
			String()

	docStyle = lipgloss.NewStyle().Margin(1, 2)
	
	activeTabBorder = lipgloss.Border{
		Top:         "─",
		Bottom:      " ",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "┘",
		BottomRight: "└",
	}

	tabBorder = lipgloss.Border{
		Top:         "─",
		Bottom:      "─",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "┴",
		BottomRight: "┴",
	}

	tab = lipgloss.NewStyle().
		Border(tabBorder, true).
		BorderForeground(highlight).
		Padding(0, 1)

	activeTab = tab.Copy().Border(activeTabBorder, true)

	tabGap = tab.Copy().
		BorderTop(false).
		BorderLeft(false).
		BorderRight(false).
		BorderBottom(true).
		BorderForeground(subtle).
		Padding(0, 1)
)

type model struct {
	Tabs       []string
	ActiveTab  int
	User       data.User
	WindowSize tea.WindowSizeMsg
}

func InitialModel() model {
	return model{
		Tabs:      []string{"About", "Experience", "Projects", "Skills"},
		ActiveTab: 0,
		User:      data.GetUser(),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch keypress := msg.String(); keypress {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "right", "l":
			m.ActiveTab = min(m.ActiveTab+1, len(m.Tabs)-1)
			return m, nil
		case "left", "h":
			m.ActiveTab = max(m.ActiveTab-1, 0)
			return m, nil
		}
	case tea.WindowSizeMsg:
		m.WindowSize = msg
	}
	return m, nil
}

func (m model) View() string {
	doc := strings.Builder{}

	// Tabs
	var renderedTabs []string
	for i, t := range m.Tabs {
		var style lipgloss.Style
		isFirst, isLast, isActive := i == 0, i == len(m.Tabs)-1, i == m.ActiveTab
		if isActive {
			style = activeTab
		} else {
			style = tab
		}
		border, _, _, _, _ := style.GetBorder()
		if isFirst && isActive {
			border.BottomLeft = "│"
		} else if isFirst && !isActive {
			border.BottomLeft = "├"
		} else if isLast && isActive {
			border.BottomRight = "│"
		} else if isLast && !isActive {
			border.BottomRight = "┤"
		}
		style = style.Border(border)
		renderedTabs = append(renderedTabs, style.Render(t))
	}

	row := lipgloss.JoinHorizontal(lipgloss.Top, renderedTabs...)
	gap := tabGap.Copy().
		Width(max(0, m.WindowSize.Width-lipgloss.Width(row)-2)).
		Render("") // Fill remaining width
	row = lipgloss.JoinHorizontal(lipgloss.Bottom, row, gap)
	doc.WriteString(row + "\n\n")

	// Help / Navigation Footer
	footer := lipgloss.NewStyle().
		Foreground(subtle).
		MarginTop(1).
		Render("←/→: navigate • q: quit")

	// Content
	content := ""
	switch m.ActiveTab {
	case 0: // About
		content = m.renderAbout()
	case 1: // Experience
		content = m.renderExperience()
	case 2: // Projects
		content = m.renderProjects()
	case 3: // Skills
		content = m.renderSkills()
	}

	doc.WriteString(content)
	doc.WriteString("\n" + footer)

	return docStyle.Render(doc.String())
}

func (m model) renderAbout() string {
	var s strings.Builder

	// ASCII Banner
	banner := `
 ██╗  ██╗███████╗███╗   ███╗ █████╗ ███╗   ██╗██╗████████╗██╗  ██╗██╗███╗   ██╗
 ██║  ██║██╔════╝████╗ ████║██╔══██╗████╗  ██║██║╚══██╔══╝██║  ██║██║████╗  ██║
 ███████║█████╗  ██╔████╔██║███████║██╔██╗ ██║██║   ██║   ███████║██║██╔██╗ ██║
 ██╔══██║██╔══╝  ██║╚██╔╝██║██╔══██║██║╚██╗██║██║   ██║   ██╔══██║██║██║╚██╗██║
 ██║  ██║███████╗██║ ╚═╝ ██║██║  ██║██║ ╚████║██║   ██║   ██║  ██║██║██║ ╚████║
 ╚═╝  ╚═╝╚══════╝╚═╝     ╚═╝╚═╝  ╚═╝╚═╝  ╚═══╝╚═╝   ╚═╝   ╚═╝  ╚═╝╚═╝╚═╝  ╚═══╝
`
	s.WriteString(lipgloss.NewStyle().Foreground(highlight).Render(banner) + "\n")

	// Taglines / Subtitle
	tagline := lipgloss.NewStyle().
		Foreground(info).
		Italic(true).
		Bold(true).
		MarginLeft(13).
		Render("Full Stack Developer & AI Enthusiast")
	s.WriteString(tagline + "\n\n")

	// Bio Section
	bio := lipgloss.NewStyle().
		Width(60).
		MarginLeft(8).
		Render(fmt.Sprintf("Hi, I am %s!\n%s", m.User.Name, m.User.Bio))
	s.WriteString(bio + "\n\n")

	// Socials Section
	s.WriteString(lipgloss.NewStyle().Bold(true).Foreground(special).MarginLeft(8).Render("Connect with me:") + "\n")
	for _, social := range m.User.Socials {
		display := social.Display
		if display == "" {
			display = social.URL
		}
		s.WriteString(fmt.Sprintf("%s  %s: %s\n", strings.Repeat(" ", 8), lipgloss.NewStyle().Foreground(info).Render(social.Platform), display))
	}

	return s.String()
}

func (m model) renderExperience() string {
	var s strings.Builder
	for _, job := range m.User.Experience {
		s.WriteString(lipgloss.NewStyle().Bold(true).Foreground(special).Render(fmt.Sprintf("%s @ %s", job.Title, job.Company)) + "\n")
		s.WriteString(lipgloss.NewStyle().Faint(true).Render(fmt.Sprintf("%s | %s", job.StartDate, job.EndDate)) + "\n\n")
		s.WriteString(job.Description + "\n\n")
		for _, ach := range job.Achievements {
			s.WriteString(checkMark + ach + "\n")
		}
		s.WriteString("\n" + strings.Repeat("-", 40) + "\n\n")
	}
	return s.String()
}

func (m model) renderProjects() string {
	var s strings.Builder
	for _, proj := range m.User.Projects {
		s.WriteString(lipgloss.NewStyle().Bold(true).Foreground(highlight).Render(proj.Title) + "\n")
		s.WriteString(proj.Description + "\n")
		if len(proj.Technologies) > 0 {
			s.WriteString(lipgloss.NewStyle().Faint(true).Render("[" + strings.Join(proj.Technologies, ", ") + "]") + "\n")
		}
		if proj.GitHubURL != "" {
			s.WriteString("Link: " + proj.GitHubURL + "\n")
		}
		s.WriteString("\n")
	}
	return s.String()
}

func (m model) renderSkills() string {
	var s strings.Builder
	for _, cat := range m.User.Skills {
		s.WriteString(lipgloss.NewStyle().Bold(true).Underline(true).Render(cat.Name) + "\n")
		s.WriteString(strings.Join(cat.Skills, " • ") + "\n\n")
	}
	return s.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
