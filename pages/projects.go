package pages

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ProjectsPage represents the projects page of the portfolio
type ProjectsPage struct {
	width  int
	height int
}

// NewProjectsPage creates a new instance of ProjectsPage
func NewProjectsPage() ProjectsPage {
	return ProjectsPage{}
}

// Init implements tea.Model
func (p ProjectsPage) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (p ProjectsPage) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.width = msg.Width
		p.height = msg.Height
	}

	return p, nil
}

// View implements tea.Model
func (p ProjectsPage) View() string {
	if p.width == 0 {
		return "Loading..."
	}

	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(2, 4).
		Align(lipgloss.Center)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("86")).
			Bold(true).
			Render("🚀 Projects"),
		"",
		"Coming soon...",
		"",
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Render("Navigate with ← → or h/l keys"),
	)

	container := style.Render(content)

	return lipgloss.Place(
		p.width, p.height,
		lipgloss.Center, lipgloss.Center,
		container,
	)
}

// SetSize updates the dimensions of the projects page
func (p *ProjectsPage) SetSize(width, height int) {
	p.width = width
	p.height = height
}
