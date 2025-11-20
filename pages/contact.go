package pages

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ContactPage represents the contact page of the portfolio
type ContactPage struct {
	width  int
	height int
}

// NewContactPage creates a new instance of ContactPage
func NewContactPage() ContactPage {
	return ContactPage{}
}

// Init implements tea.Model
func (c ContactPage) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (c ContactPage) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		c.width = msg.Width
		c.height = msg.Height
	}

	return c, nil
}

// View implements tea.Model
func (c ContactPage) View() string {
	if c.width == 0 {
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
			Render("📧 Contact"),
		"",
		"Coming soon...",
		"",
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Render("Navigate with ← → or h/l keys"),
	)

	container := style.Render(content)

	return lipgloss.Place(
		c.width, c.height,
		lipgloss.Center, lipgloss.Center,
		container,
	)
}

// SetSize updates the dimensions of the contact page
func (c *ContactPage) SetSize(width, height int) {
	c.width = width
	c.height = height
}
