package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yyewolf/portfoliosh/pages"
)

type Model struct {
	// CurrentPage represents the current page being viewed
	CurrentPage int

	// Pages
	homePage     pages.HomePage
	blogPage     pages.BlogPage
	projectsPage pages.ProjectsPage
	contactPage  pages.ContactPage

	// Terminal dimensions
	width  int
	height int
}

const (
	HomePageIndex = iota
	BlogPageIndex
	ProjectsPageIndex
	ContactPageIndex
)

func InitialModel() Model {
	return Model{
		CurrentPage:  HomePageIndex,
		homePage:     pages.NewHomePage(),
		blogPage:     pages.NewBlogPage(),
		projectsPage: pages.NewProjectsPage(),
		contactPage:  pages.NewContactPage(),
	}
}

func (m Model) Init() tea.Cmd {
	return m.homePage.Init()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Update all pages with new dimensions
		m.homePage.SetSize(msg.Width, msg.Height)
		m.blogPage.SetSize(msg.Width, msg.Height)
		m.projectsPage.SetSize(msg.Width, msg.Height)
		m.contactPage.SetSize(msg.Width, msg.Height)

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "right", "l":
			m.CurrentPage = (m.CurrentPage + 1) % 4
			return m, m.getCurrentPageInitCmd()

		case "left", "h":
			m.CurrentPage = (m.CurrentPage - 1 + 4) % 4
			return m, m.getCurrentPageInitCmd()
		}
	}

	// Update the current page
	switch m.CurrentPage {
	case HomePageIndex:
		var homeModel tea.Model
		homeModel, cmd = m.homePage.Update(msg)
		m.homePage = homeModel.(pages.HomePage)

	case BlogPageIndex:
		var blogModel tea.Model
		blogModel, cmd = m.blogPage.Update(msg)
		m.blogPage = blogModel.(pages.BlogPage)

	case ProjectsPageIndex:
		var projectsModel tea.Model
		projectsModel, cmd = m.projectsPage.Update(msg)
		m.projectsPage = projectsModel.(pages.ProjectsPage)

	case ContactPageIndex:
		var contactModel tea.Model
		contactModel, cmd = m.contactPage.Update(msg)
		m.contactPage = contactModel.(pages.ContactPage)
	}

	return m, cmd
}

func (m Model) View() string {
	var pageContent string
	switch m.CurrentPage {
	case HomePageIndex:
		pageContent = m.homePage.View()
	case BlogPageIndex:
		pageContent = m.blogPage.View()
	case ProjectsPageIndex:
		pageContent = m.projectsPage.View()
	case ContactPageIndex:
		pageContent = m.contactPage.View()
	default:
		pageContent = m.homePage.View()
	}

	// Add page indicator at the bottom
	pageIndicator := m.renderPageIndicator()

	// Combine page content with indicator
	return lipgloss.JoinVertical(
		lipgloss.Center,
		pageContent,
		pageIndicator,
	)
}

// getCurrentPageInitCmd returns the init command for the current page
func (m Model) getCurrentPageInitCmd() tea.Cmd {
	switch m.CurrentPage {
	case HomePageIndex:
		return m.homePage.Init()
	case BlogPageIndex:
		return m.blogPage.Init()
	case ProjectsPageIndex:
		return m.projectsPage.Init()
	case ContactPageIndex:
		return m.contactPage.Init()
	default:
		return nil
	}
}

// getPageNames returns all page names
func (m Model) getPageNames() []string {
	return []string{"Home", "Blog", "Projects", "Contact"}
}

// renderPageIndicator creates a visual page indicator
func (m Model) renderPageIndicator() string {
	pageNames := m.getPageNames()
	dots := make([]string, len(pageNames))

	for i, name := range pageNames {
		if i == m.CurrentPage {
			// Current page - highlighted
			dots[i] = lipgloss.NewStyle().
				Foreground(lipgloss.Color("86")).
				Bold(true).
				Render("● " + name)
		} else {
			// Other pages - dimmed
			dots[i] = lipgloss.NewStyle().
				Foreground(lipgloss.Color("240")).
				Render("○ " + name)
		}
	}

	// Join with proper spacing between items
	spacer := lipgloss.NewStyle().Render("   ")
	var spacedDots []string
	for i, dot := range dots {
		spacedDots = append(spacedDots, dot)
		if i < len(dots)-1 {
			spacedDots = append(spacedDots, spacer)
		}
	}

	indicatorStyle := lipgloss.NewStyle().
		Align(lipgloss.Center).
		Margin(1, 0)

	return indicatorStyle.Render(lipgloss.JoinHorizontal(lipgloss.Center, spacedDots...))
}
