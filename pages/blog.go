package pages

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// BlogPage represents the blog page of the portfolio
type BlogPage struct {
	width  int
	height int
}

// NewBlogPage creates a new instance of BlogPage
func NewBlogPage() BlogPage {
	return BlogPage{}
}

// Init implements tea.Model
func (b BlogPage) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (b BlogPage) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		b.width = msg.Width
		b.height = msg.Height
	}

	return b, nil
}

// View implements tea.Model
func (b BlogPage) View() string {
	if b.width == 0 {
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
			Render("📝 Blog"),
		"",
		"Coming soon...",
		"",
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Render("Navigate with ← → or h/l keys"),
	)

	container := style.Render(content)

	return lipgloss.Place(
		b.width, b.height,
		lipgloss.Center, lipgloss.Center,
		container,
	)
}

// SetSize updates the dimensions of the blog page
func (b *BlogPage) SetSize(width, height int) {
	b.width = width
	b.height = height
}
