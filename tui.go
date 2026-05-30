package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type appScreen int

const (
	screenHome appScreen = iota
	screenProjectList
	screenProjectDetail
	screenProjectForm
	screenStatusSelect
	screenDeleteConfirm
	screenSearchInput
	screenReport
)

type listMode int

const (
	listModeAll listMode = iota
	listModeSequential
	listModeBinaryProject
	listModeBinaryClient
	listModeDeadline
	listModePayment
)

type searchMode int

const (
	searchModeSequential searchMode = iota
	searchModeBinaryProject
	searchModeBinaryClient
)

type formMode int

const (
	formModeAdd formMode = iota
	formModeEdit
)

const (
	menuIndexAdd = iota
	menuIndexAllProjects
	menuIndexSearchSequential
	menuIndexSearchBinaryProject
	menuIndexSearchBinaryClient
	menuIndexSortDeadline
	menuIndexSortPayment
	menuIndexReport
	menuIndexQuit
)

var homeMenuItems = []string{
	"Tambah proyek",
	"Lihat semua proyek",
	"Cari proyek - Sequential Search",
	"Cari proyek - Binary Search nama proyek",
	"Cari proyek - Binary Search nama klien",
	"Urutkan deadline - Selection Sort",
	"Urutkan bayaran tertinggi - Insertion Sort",
	"Laporan proyek",
	"Keluar",
}

var statusOptions = []string{StatusInProgress, StatusDone, StatusPending}

var (
	colorPink    = lipgloss.Color("213")
	colorRose    = lipgloss.Color("204")
	colorPurple  = lipgloss.Color("183")
	colorMint    = lipgloss.Color("157")
	colorSubtle  = lipgloss.Color("182")

	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorPink)
	subtleStyle   = lipgloss.NewStyle().Foreground(colorSubtle)
	selectedStyle = lipgloss.NewStyle().Foreground(colorPink).Bold(true)
	accentStyle   = lipgloss.NewStyle().Foreground(colorPurple)
	errorStyle    = lipgloss.NewStyle().Foreground(colorRose).Bold(true)
	successStyle  = lipgloss.NewStyle().Foreground(colorMint).Bold(true)
	dividerStyle  = lipgloss.NewStyle().Foreground(colorPink)
	baseBoxStyle  = lipgloss.NewStyle().Padding(1, 2).Border(lipgloss.RoundedBorder()).BorderForeground(colorPink)
)

type appModel struct {
	screen appScreen

	width  int
	height int

	projects    []Project
	storagePath string
	message     string
	errMessage  string

	homeCursor int
	homeOffset int

	listMode        listMode
	listTitle       string
	visibleProjects []Project
	listCursor      int
	listOffset      int

	selectedProjectID  int
	detailActionCursor int

	formMode         formMode
	formProjectID    int
	formFields       []string
	formCursor       int
	formStatus       int
	formStatusLocked bool

	statusCursor  int
	confirmCursor int

	searchMode  searchMode
	searchTitle string
	searchQuery string

	reportOffset int
}

func NewAppModel(projects []Project, storagePath string) appModel {
	model := appModel{
		screen:      screenHome,
		width:       100,
		height:      32,
		projects:    cloneProjects(projects),
		storagePath: storagePath,
	}
	model.openProjectList("Semua Proyek", listModeAll)
	model.screen = screenHome
	return model
}

func (m appModel) Init() tea.Cmd {
	return tea.ClearScreen
}

func (m appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = size.Width
		m.height = size.Height
		m.ensureHomeMenuVisible()
		m.ensureListCursorVisible()
		m.reportOffset = clampCursor(m.reportOffset, len(m.reportLines()))
		return m, tea.ClearScreen
	}

	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	if key.String() == "ctrl+c" {
		return m, tea.Quit
	}

	oldScreen := m.screen
	m.message = ""
	m.errMessage = ""

	var cmd tea.Cmd
	switch m.screen {
	case screenHome:
		m, cmd = m.updateHome(key)
	case screenProjectList:
		m, cmd = m.updateProjectList(key)
	case screenProjectDetail:
		m, cmd = m.updateProjectDetail(key)
	case screenProjectForm:
		m, cmd = m.updateProjectForm(key)
	case screenStatusSelect:
		m, cmd = m.updateStatusSelect(key)
	case screenDeleteConfirm:
		m, cmd = m.updateDeleteConfirm(key)
	case screenSearchInput:
		m, cmd = m.updateSearchInput(key)
	case screenReport:
		m, cmd = m.updateReport(key)
	}

	if cmd != nil {
		return m, cmd
	}
	if m.screen != oldScreen {
		return m, tea.ClearScreen
	}
	return m, nil
}

func (m appModel) View() string {
	var body string
	switch m.screen {
	case screenHome:
		body = m.viewHome()
	case screenProjectList:
		body = m.viewProjectList()
	case screenProjectDetail:
		body = m.viewProjectDetail()
	case screenProjectForm:
		body = m.viewProjectForm()
	case screenStatusSelect:
		body = m.viewStatusSelect()
	case screenDeleteConfirm:
		body = m.viewDeleteConfirm()
	case screenSearchInput:
		body = m.viewSearchInput()
	case screenReport:
		body = m.viewReport()
	default:
		body = "Screen tidak dikenal."
	}

	return m.renderFrame(body)
}

func (m appModel) updateHome(key tea.KeyMsg) (appModel, tea.Cmd) {
	switch key.String() {
	case "up", "k":
		m.homeCursor = moveCursor(m.homeCursor, len(homeMenuItems), -1)
		m.ensureHomeMenuVisible()
	case "down", "j":
		m.homeCursor = moveCursor(m.homeCursor, len(homeMenuItems), 1)
		m.ensureHomeMenuVisible()
	case "enter":
		switch m.homeCursor {
		case menuIndexAdd:
			m.startAddForm()
		case menuIndexAllProjects:
			m.openProjectList("Semua Proyek", listModeAll)
		case menuIndexSearchSequential:
			m.startSearch(searchModeSequential, "Sequential Search")
		case menuIndexSearchBinaryProject:
			m.startSearch(searchModeBinaryProject, "Binary Search - Nama Proyek")
		case menuIndexSearchBinaryClient:
			m.startSearch(searchModeBinaryClient, "Binary Search - Nama Klien")
		case menuIndexSortDeadline:
			m.openProjectList("Deadline Terdekat - Selection Sort", listModeDeadline)
		case menuIndexSortPayment:
			m.openProjectList("Bayaran Tertinggi - Insertion Sort", listModePayment)
		case menuIndexReport:
			m.reportOffset = 0
			m.screen = screenReport
		case menuIndexQuit:
			return m, tea.Quit
		}
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m appModel) updateProjectList(key tea.KeyMsg) (appModel, tea.Cmd) {
	switch key.String() {
	case "esc", "backspace":
		m.screen = screenHome
	case "up", "k":
		m.listCursor = moveCursor(m.listCursor, len(m.visibleProjects), -1)
		m.ensureListCursorVisible()
	case "down", "j":
		m.listCursor = moveCursor(m.listCursor, len(m.visibleProjects), 1)
		m.ensureListCursorVisible()
	case "pgup":
		m.listCursor -= m.projectListRows()
		if m.listCursor < 0 {
			m.listCursor = 0
		}
		m.ensureListCursorVisible()
	case "pgdown":
		m.listCursor += m.projectListRows()
		m.listCursor = clampCursor(m.listCursor, len(m.visibleProjects))
		m.ensureListCursorVisible()
	case "enter":
		if len(m.visibleProjects) == 0 {
			return m, nil
		}
		m.selectedProjectID = m.visibleProjects[m.listCursor].ID
		m.detailActionCursor = 0
		m.screen = screenProjectDetail
	}
	return m, nil
}

func (m appModel) updateProjectDetail(key tea.KeyMsg) (appModel, tea.Cmd) {
	project, ok := m.selectedProject()
	if !ok {
		m.refreshVisibleProjects()
		m.screen = screenProjectList
		return m, nil
	}

	actions := detailActions(project)
	m.detailActionCursor = clampCursor(m.detailActionCursor, len(actions))

	switch key.String() {
	case "esc", "backspace":
		m.screen = screenProjectList
	case "up", "k":
		m.detailActionCursor = moveCursor(m.detailActionCursor, len(actions), -1)
	case "down", "j":
		m.detailActionCursor = moveCursor(m.detailActionCursor, len(actions), 1)
	case "enter":
		switch actions[m.detailActionCursor] {
		case "Ubah proyek":
			m.startEditForm()
		case "Update status":
			m.statusCursor = statusIndex(project.Status)
			m.screen = screenStatusSelect
		case "Hapus proyek":
			m.confirmCursor = 0
			m.screen = screenDeleteConfirm
		case "Kembali":
			m.screen = screenProjectList
		}
	}
	return m, nil
}

func (m appModel) updateProjectForm(key tea.KeyMsg) (appModel, tea.Cmd) {
	switch key.String() {
	case "esc":
		if m.formMode == formModeEdit {
			m.screen = screenProjectDetail
		} else {
			m.screen = screenHome
		}
	case "up":
		m.formCursor = moveCursor(m.formCursor, 5, -1)
	case "down":
		m.formCursor = moveCursor(m.formCursor, 5, 1)
	case "left":
		if m.formCursor == 4 && !m.formStatusLocked {
			m.formStatus = moveCursor(m.formStatus, len(statusOptions), -1)
		}
	case "right":
		if m.formCursor == 4 && !m.formStatusLocked {
			m.formStatus = moveCursor(m.formStatus, len(statusOptions), 1)
		}
	case "backspace":
		if m.formCursor < 4 {
			m.formFields[m.formCursor] = backspaceFormField(m.formCursor, m.formFields[m.formCursor])
		}
	case "enter":
		if m.formCursor < 4 {
			m.formCursor++
			return m, nil
		}
		m.submitProjectForm()
	default:
		if m.formCursor < 4 && len(key.Runes) > 0 {
			m.formFields[m.formCursor] = appendFormRunes(m.formCursor, m.formFields[m.formCursor], key.Runes)
		}
	}
	return m, nil
}

func (m appModel) updateStatusSelect(key tea.KeyMsg) (appModel, tea.Cmd) {
	project, ok := m.selectedProject()
	if !ok {
		m.errMessage = "Proyek tidak ditemukan."
		m.screen = screenProjectList
		return m, nil
	}
	if project.Status == StatusDone {
		m.errMessage = "Status proyek selesai tidak bisa diubah."
		m.screen = screenProjectDetail
		return m, nil
	}

	switch key.String() {
	case "esc", "backspace":
		m.screen = screenProjectDetail
	case "up", "left", "k":
		m.statusCursor = moveCursor(m.statusCursor, len(statusOptions), -1)
	case "down", "right", "j":
		m.statusCursor = moveCursor(m.statusCursor, len(statusOptions), 1)
	case "enter":
		index := FindProjectIndexByID(m.projects, m.selectedProjectID)
		if index == -1 {
			m.errMessage = "Proyek tidak ditemukan."
			m.screen = screenProjectList
			return m, nil
		}
		m.projects[index].Status = statusOptions[m.statusCursor]
		if !m.persist() {
			return m, nil
		}
		m.refreshVisibleProjects()
		m.message = "Status proyek berhasil diperbarui."
		m.screen = screenProjectDetail
	}
	return m, nil
}

func (m appModel) updateDeleteConfirm(key tea.KeyMsg) (appModel, tea.Cmd) {
	switch key.String() {
	case "esc", "backspace":
		m.screen = screenProjectDetail
	case "left", "up", "k":
		m.confirmCursor = moveCursor(m.confirmCursor, 2, -1)
	case "right", "down", "j":
		m.confirmCursor = moveCursor(m.confirmCursor, 2, 1)
	case "enter":
		if m.confirmCursor == 0 {
			m.screen = screenProjectDetail
			return m, nil
		}
		index := FindProjectIndexByID(m.projects, m.selectedProjectID)
		if index == -1 {
			m.errMessage = "Proyek tidak ditemukan."
			m.screen = screenProjectList
			return m, nil
		}
		m.projects = append(m.projects[:index], m.projects[index+1:]...)
		if !m.persist() {
			return m, nil
		}
		m.refreshVisibleProjects()
		m.listCursor = clampCursor(m.listCursor, len(m.visibleProjects))
		m.ensureListCursorVisible()
		m.message = "Proyek berhasil dihapus."
		m.screen = screenProjectList
	}
	return m, nil
}

func (m appModel) updateSearchInput(key tea.KeyMsg) (appModel, tea.Cmd) {
	switch key.String() {
	case "esc":
		m.screen = screenHome
	case "up", "k":
		m.listCursor = moveCursor(m.listCursor, len(m.visibleProjects), -1)
		m.ensureListCursorVisible()
	case "down", "j":
		m.listCursor = moveCursor(m.listCursor, len(m.visibleProjects), 1)
		m.ensureListCursorVisible()
	case "pgup":
		m.listCursor -= m.searchRows()
		if m.listCursor < 0 {
			m.listCursor = 0
		}
		m.ensureListCursorVisible()
	case "pgdown":
		m.listCursor += m.searchRows()
		m.listCursor = clampCursor(m.listCursor, len(m.visibleProjects))
		m.ensureListCursorVisible()
	case "backspace":
		m.searchQuery = dropLastRune(m.searchQuery)
		m.refreshSearchResults()
	case "enter":
		if len(m.visibleProjects) == 0 {
			m.errMessage = "Tidak ada proyek yang cocok."
			return m, nil
		}
		m.selectedProjectID = m.visibleProjects[m.listCursor].ID
		m.detailActionCursor = 0
		m.screen = screenProjectDetail
	default:
		if len(key.Runes) > 0 {
			m.searchQuery += string(key.Runes)
			m.refreshSearchResults()
		}
	}
	return m, nil
}

func (m appModel) updateReport(key tea.KeyMsg) (appModel, tea.Cmd) {
	lines := m.reportLines()
	maxOffset := maxInt(0, len(lines)-m.reportRows())

	switch key.String() {
	case "esc", "backspace":
		m.screen = screenHome
	case "up", "k":
		if m.reportOffset > 0 {
			m.reportOffset--
		}
	case "down", "j":
		if m.reportOffset < maxOffset {
			m.reportOffset++
		}
	case "pgup":
		m.reportOffset -= m.reportRows()
		if m.reportOffset < 0 {
			m.reportOffset = 0
		}
	case "pgdown":
		m.reportOffset += m.reportRows()
		if m.reportOffset > maxOffset {
			m.reportOffset = maxOffset
		}
	}
	return m, nil
}

func (m *appModel) openProjectList(title string, mode listMode) {
	m.listTitle = title
	m.listMode = mode
	m.searchQuery = ""
	m.refreshVisibleProjects()
	m.listCursor = 0
	m.listOffset = 0
	m.screen = screenProjectList
}

func (m *appModel) refreshVisibleProjects() {
	switch m.listMode {
	case listModeAll:
		m.visibleProjects = cloneProjects(m.projects)
	case listModeSequential:
		if strings.TrimSpace(m.searchQuery) == "" {
			m.visibleProjects = cloneProjects(m.projects)
		} else {
			m.visibleProjects = SequentialSearch(m.projects, m.searchQuery)
		}
	case listModeBinaryProject:
		m.visibleProjects = filterProjects(sortByProjectName(m.projects), m.searchQuery, func(project Project) string {
			return project.ProjectName
		})
	case listModeBinaryClient:
		m.visibleProjects = filterProjects(sortByClientName(m.projects), m.searchQuery, func(project Project) string {
			return project.ClientName
		})
	case listModeDeadline:
		m.visibleProjects = SelectionSortByDeadline(m.projects)
	case listModePayment:
		m.visibleProjects = InsertionSortByPaymentDesc(m.projects)
	}
	m.listCursor = clampCursor(m.listCursor, len(m.visibleProjects))
	m.ensureListCursorVisible()
}

func (m *appModel) refreshSearchResults() {
	m.refreshVisibleProjects()
	m.listCursor = clampCursor(m.listCursor, len(m.visibleProjects))
	m.ensureListCursorVisible()
}

func (m *appModel) startSearch(mode searchMode, title string) {
	m.searchMode = mode
	m.searchTitle = title
	m.searchQuery = ""
	m.listTitle = title
	m.listCursor = 0
	m.listOffset = 0

	switch mode {
	case searchModeSequential:
		m.listMode = listModeSequential
	case searchModeBinaryProject:
		m.listMode = listModeBinaryProject
	case searchModeBinaryClient:
		m.listMode = listModeBinaryClient
	}

	m.refreshSearchResults()
	m.screen = screenSearchInput
}

func (m *appModel) startAddForm() {
	m.formMode = formModeAdd
	m.formProjectID = 0
	m.formFields = []string{"", "", "", ""}
	m.formCursor = 0
	m.formStatus = 0
	m.formStatusLocked = false
	m.screen = screenProjectForm
}

func (m *appModel) startEditForm() {
	project, ok := m.selectedProject()
	if !ok {
		m.errMessage = "Proyek tidak ditemukan."
		m.screen = screenProjectList
		return
	}
	m.formMode = formModeEdit
	m.formProjectID = project.ID
	m.formFields = []string{
		project.ProjectName,
		project.ClientName,
		project.Deadline,
		strconv.Itoa(project.Payment),
	}
	m.formCursor = 0
	m.formStatus = statusIndex(project.Status)
	m.formStatusLocked = project.Status == StatusDone
	m.screen = screenProjectForm
}

func (m *appModel) submitProjectForm() {
	payment, err := strconv.Atoi(strings.TrimSpace(m.formFields[3]))
	if err != nil {
		m.errMessage = "Bayaran harus berupa angka."
		return
	}

	project := Project{
		ID:          NextProjectID(m.projects),
		ProjectName: strings.TrimSpace(m.formFields[0]),
		ClientName:  strings.TrimSpace(m.formFields[1]),
		Deadline:    strings.TrimSpace(m.formFields[2]),
		Payment:     payment,
		Status:      statusOptions[m.formStatus],
	}
	if m.formMode == formModeEdit {
		project.ID = m.formProjectID
	}

	if err := ValidateProject(project); err != nil {
		m.errMessage = err.Error()
		return
	}

	if m.formMode == formModeAdd {
		m.projects = append(m.projects, project)
		m.selectedProjectID = project.ID
		m.listMode = listModeAll
		m.listTitle = "Semua Proyek"
	} else {
		index := FindProjectIndexByID(m.projects, project.ID)
		if index == -1 {
			m.errMessage = "Proyek tidak ditemukan."
			return
		}
		m.projects[index] = project
	}

	if !m.persist() {
		return
	}

	m.refreshVisibleProjects()
	m.listCursor = indexOfVisibleProject(m.visibleProjects, project.ID)
	m.ensureListCursorVisible()
	if m.formMode == formModeAdd {
		m.message = "Proyek berhasil ditambahkan."
		m.screen = screenProjectList
	} else {
		m.message = "Proyek berhasil diubah."
		m.screen = screenProjectDetail
	}
}

func (m *appModel) persist() bool {
	if m.storagePath == "" {
		return true
	}
	if err := SaveProjects(m.storagePath, m.projects); err != nil {
		m.errMessage = fmt.Sprintf("Gagal menyimpan data: %v", err)
		return false
	}
	return true
}

func (m appModel) selectedProject() (Project, bool) {
	index := FindProjectIndexByID(m.projects, m.selectedProjectID)
	if index == -1 {
		return Project{}, false
	}
	return m.projects[index], true
}

func (m appModel) viewHome() string {
	divider := dividerStyle.Render("── ✿ ──────────────────────────────")
	rows := m.homeMenuRows()
	start := m.homeOffset
	end := start + rows
	if end > len(homeMenuItems) {
		end = len(homeMenuItems)
	}

	var builder strings.Builder
	builder.WriteString(titleStyle.Render("✿ Manajemen & Tracking Freelance"))
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("  Kelola proyekmu dengan mudah dan elegan"))
	builder.WriteString("\n")
	builder.WriteString(divider)
	builder.WriteString("\n\n")

	if m.homeOffset > 0 {
		builder.WriteString(subtleStyle.Render("  more above"))
		builder.WriteString("\n")
	}
	for i := start; i < end; i++ {
		builder.WriteString(cursorLine(i == m.homeCursor, homeMenuItems[i]))
		builder.WriteString("\n")
	}
	if end < len(homeMenuItems) {
		builder.WriteString(subtleStyle.Render("  more below"))
		builder.WriteString("\n")
	}

	builder.WriteString(m.viewMessages())
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("↑↓ navigasi  ·  Enter pilih  ·  q keluar"))
	return builder.String()
}

func (m appModel) viewProjectList() string {
	var builder strings.Builder
	builder.WriteString(titleStyle.Render("✿ " + m.listTitle))
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("  Enter lihat detail  ·  Esc kembali"))
	builder.WriteString("\n\n")

	if len(m.visibleProjects) == 0 {
		builder.WriteString("Belum ada proyek yang bisa ditampilkan.\n")
	} else {
		if m.listOffset > 0 {
			builder.WriteString(subtleStyle.Render("  more above"))
			builder.WriteString("\n")
		}
		for i, project := range m.visibleProjectWindow(m.projectListRows()) {
			actualIndex := m.listOffset + i
			builder.WriteString(cursorLine(actualIndex == m.listCursor, m.projectLine(project)))
			builder.WriteString("\n")
		}
		if m.listOffset+m.projectListRows() < len(m.visibleProjects) {
			builder.WriteString(subtleStyle.Render("  more below"))
			builder.WriteString("\n")
		}
	}

	builder.WriteString(m.viewMessages())
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("Up/Down navigasi | Enter detail | Esc back"))
	return builder.String()
}

func (m appModel) viewProjectDetail() string {
	project, ok := m.selectedProject()
	if !ok {
		return errorStyle.Render("Proyek tidak ditemukan.") + "\n\n" + subtleStyle.Render("Esc untuk kembali")
	}

	var builder strings.Builder
	builder.WriteString(titleStyle.Render("✿ Detail Proyek"))
	builder.WriteString("\n\n")
	builder.WriteString(fmt.Sprintf("ID       : %d\n", project.ID))
	builder.WriteString(fmt.Sprintf("Proyek   : %s\n", project.ProjectName))
	builder.WriteString(fmt.Sprintf("Klien    : %s\n", project.ClientName))
	builder.WriteString(fmt.Sprintf("Deadline : %s\n", project.Deadline))
	builder.WriteString(fmt.Sprintf("Bayaran  : %s\n", formatRupiah(project.Payment)))
	builder.WriteString(fmt.Sprintf("Status   : %s\n\n", project.Status))

	actions := detailActions(project)
	for i, action := range actions {
		builder.WriteString(cursorLine(i == m.detailActionCursor, action))
		builder.WriteString("\n")
	}

	if project.Status == StatusDone {
		builder.WriteString("\n")
		builder.WriteString(subtleStyle.Render("Status selesai dikunci dan tidak bisa di-update."))
		builder.WriteString("\n")
	}

	builder.WriteString(m.viewMessages())
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("Up/Down navigasi | Enter pilih | Esc back"))
	return builder.String()
}

func (m appModel) viewProjectForm() string {
	labels := []string{"Nama proyek", "Nama klien", "Deadline (YYYY-MM-DD)", "Bayaran", "Status"}
	title := "✿ Tambah Proyek"
	if m.formMode == formModeEdit {
		title = "✿ Ubah Proyek"
	}

	var builder strings.Builder
	builder.WriteString(titleStyle.Render(title))
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("Deadline hanya angka, otomatis jadi YYYY-MM-DD. Bayaran hanya angka."))
	builder.WriteString("\n\n")

	for i := 0; i < 4; i++ {
		value := m.formFields[i]
		if i == 3 && value != "" {
			if payment, err := strconv.Atoi(value); err == nil {
				value = formatRupiah(payment)
			}
		}
		if value == "" && i == m.formCursor {
			value = "_"
		}
		builder.WriteString(cursorLine(i == m.formCursor, fmt.Sprintf("%s: %s", labels[i], value)))
		builder.WriteString("\n")
	}

	statusValue := statusOptions[m.formStatus]
	if m.formStatusLocked {
		statusValue += " (terkunci)"
	}
	statusLine := fmt.Sprintf("%s: %s", labels[4], statusValue)
	builder.WriteString(cursorLine(m.formCursor == 4, statusLine))
	builder.WriteString("\n")

	builder.WriteString(m.viewMessages())
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("Enter lanjut/submit | Left/Right ganti status | Esc batal"))
	return builder.String()
}

func (m appModel) viewStatusSelect() string {
	var builder strings.Builder
	builder.WriteString(titleStyle.Render("✿ Update Status Proyek"))
	builder.WriteString("\n\n")
	for i, status := range statusOptions {
		builder.WriteString(cursorLine(i == m.statusCursor, status))
		builder.WriteString("\n")
	}
	builder.WriteString(m.viewMessages())
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("Up/Down pilih status | Enter simpan | Esc back"))
	return builder.String()
}

func (m appModel) viewDeleteConfirm() string {
	project, _ := m.selectedProject()
	options := []string{"Batal", "Hapus"}

	var builder strings.Builder
	builder.WriteString(titleStyle.Render("✿ Hapus Proyek"))
	builder.WriteString("\n\n")
	builder.WriteString(fmt.Sprintf("Yakin hapus proyek %q?\n\n", project.ProjectName))
	for i, option := range options {
		builder.WriteString(cursorLine(i == m.confirmCursor, option))
		builder.WriteString("\n")
	}
	builder.WriteString(m.viewMessages())
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("Left/Right pilih | Enter konfirmasi | Esc back"))
	return builder.String()
}

func (m appModel) viewSearchInput() string {
	var builder strings.Builder
	builder.WriteString(titleStyle.Render("✿ " + m.searchTitle))
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("  Ketik untuk cari  ·  Enter lihat  ·  Esc kembali"))
	builder.WriteString("\n\n")
	builder.WriteString("Search: ")
	if m.searchQuery == "" {
		builder.WriteString(subtleStyle.Render("_"))
	} else {
		builder.WriteString(m.searchQuery)
	}
	builder.WriteString("\n\n")

	if len(m.visibleProjects) == 0 {
		builder.WriteString("Tidak ada proyek yang cocok.\n")
	} else {
		if m.listOffset > 0 {
			builder.WriteString(subtleStyle.Render("  more above"))
			builder.WriteString("\n")
		}
		for i, project := range m.visibleProjectWindow(m.searchRows()) {
			actualIndex := m.listOffset + i
			builder.WriteString(cursorLine(actualIndex == m.listCursor, m.projectLine(project)))
			builder.WriteString("\n")
		}
		if m.listOffset+m.searchRows() < len(m.visibleProjects) {
			builder.WriteString(subtleStyle.Render("  more below"))
			builder.WriteString("\n")
		}
	}

	builder.WriteString(m.viewMessages())
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("Up/Down pilih | Ketik filter | Enter detail | Esc back"))
	return builder.String()
}

func (m appModel) viewReport() string {
	report := BuildReport(m.projects)
	lines := m.reportLines()
	rows := m.reportRows()
	maxOffset := maxInt(0, len(lines)-rows)

	var builder strings.Builder
	builder.WriteString(titleStyle.Render("✿ Laporan Proyek"))
	builder.WriteString("\n\n")
	builder.WriteString(fmt.Sprintf("Proyek selesai  : %d | Total %s\n", len(report.Completed), formatRupiah(report.TotalCompletedPayment)))
	builder.WriteString(fmt.Sprintf("Proyek berjalan : %d | Total %s\n", len(report.Active), formatRupiah(report.TotalActivePayment)))
	builder.WriteString(fmt.Sprintf("Total bayaran   : %s\n\n", formatRupiah(report.TotalPayment)))

	if m.reportOffset > 0 {
		builder.WriteString(subtleStyle.Render("more above"))
		builder.WriteString("\n")
	}
	for _, line := range windowStrings(lines, m.reportOffset, rows) {
		builder.WriteString(line)
		builder.WriteString("\n")
	}
	if m.reportOffset < maxOffset {
		builder.WriteString(subtleStyle.Render("more below"))
		builder.WriteString("\n")
	}

	builder.WriteString(m.viewMessages())
	builder.WriteString("\n")
	builder.WriteString(subtleStyle.Render("Up/Down scroll | PgUp/PgDown cepat | Esc back"))
	return builder.String()
}

func (m appModel) viewMessages() string {
	var lines []string
	if m.errMessage != "" {
		lines = append(lines, "\n"+errorStyle.Render(m.errMessage))
	}
	if m.message != "" {
		lines = append(lines, "\n"+successStyle.Render(m.message))
	}
	if len(lines) == 0 {
		return "\n"
	}
	return strings.Join(lines, "")
}

func (m appModel) contentWidth() int {
	width := m.width - 8
	if width < 30 {
		return 30
	}
	return width
}

func (m appModel) contentHeight() int {
	height := m.height - 4
	if height < 5 {
		return 5
	}
	return height
}

func (m appModel) homeMenuRows() int {
	rows := m.contentHeight() - 7
	if rows < 3 {
		return 3
	}
	return rows
}

func (m *appModel) ensureHomeMenuVisible() {
	rows := m.homeMenuRows()
	if m.homeCursor < m.homeOffset {
		m.homeOffset = m.homeCursor
	}
	if m.homeCursor >= m.homeOffset+rows {
		m.homeOffset = m.homeCursor - rows + 1
	}
	maxOffset := maxInt(0, len(homeMenuItems)-rows)
	if m.homeOffset > maxOffset {
		m.homeOffset = maxOffset
	}
	if m.homeOffset < 0 {
		m.homeOffset = 0
	}
}

func (m appModel) projectListRows() int {
	rows := m.contentHeight() - 8
	if rows < 5 {
		return 5
	}
	return rows
}

func (m appModel) searchRows() int {
	rows := m.contentHeight() - 11
	if rows < 4 {
		return 4
	}
	return rows
}

func (m appModel) reportRows() int {
	rows := m.contentHeight() - 11
	if rows < 5 {
		return 5
	}
	return rows
}

func (m appModel) projectLine(project Project) string {
	line := fmt.Sprintf("%s | %s | %s | %s | %s",
		truncateText(project.ProjectName, 28),
		truncateText(project.ClientName, 16),
		project.Deadline,
		formatRupiah(project.Payment),
		project.Status,
	)
	return truncateText(line, m.contentWidth()-4)
}

func (m appModel) visibleProjectWindow(rows int) []Project {
	if len(m.visibleProjects) == 0 {
		return nil
	}
	start := m.listOffset
	if start < 0 {
		start = 0
	}
	if start > len(m.visibleProjects) {
		start = len(m.visibleProjects)
	}
	end := start + rows
	if end > len(m.visibleProjects) {
		end = len(m.visibleProjects)
	}
	return m.visibleProjects[start:end]
}

func (m *appModel) ensureListCursorVisible() {
	if len(m.visibleProjects) == 0 {
		m.listCursor = 0
		m.listOffset = 0
		return
	}
	m.listCursor = clampCursor(m.listCursor, len(m.visibleProjects))

	rows := m.projectListRows()
	if m.screen == screenSearchInput {
		rows = m.searchRows()
	}

	if m.listCursor < m.listOffset {
		m.listOffset = m.listCursor
	}
	if m.listCursor >= m.listOffset+rows {
		m.listOffset = m.listCursor - rows + 1
	}
	maxOffset := maxInt(0, len(m.visibleProjects)-rows)
	if m.listOffset > maxOffset {
		m.listOffset = maxOffset
	}
	if m.listOffset < 0 {
		m.listOffset = 0
	}
}

func (m appModel) reportLines() []string {
	report := BuildReport(m.projects)
	var lines []string
	lines = append(lines, "Selesai:")
	lines = append(lines, reportProjectLines(report.Completed)...)
	lines = append(lines, "")
	lines = append(lines, "Berjalan/Pending:")
	lines = append(lines, reportProjectLines(report.Active)...)
	for i, line := range lines {
		lines[i] = truncateText(line, m.contentWidth()-4)
	}
	return lines
}

func (m appModel) renderFrame(body string) string {
	return baseBoxStyle.
		Width(m.contentWidth()).
		Height(m.contentHeight()).
		Render(fitBodyToHeight(body, m.contentHeight()))
}

func fitBodyToHeight(body string, height int) string {
	body = strings.TrimRight(body, "\n")
	lines := strings.Split(body, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func detailActions(project Project) []string {
	if project.Status == StatusDone {
		return []string{"Ubah proyek", "Hapus proyek", "Kembali"}
	}
	return []string{"Ubah proyek", "Update status", "Hapus proyek", "Kembali"}
}

func cursorLine(selected bool, text string) string {
	if selected {
		return selectedStyle.Render("❯ " + text)
	}
	return accentStyle.Render("  ") + text
}

func reportProjectLines(projects []Project) []string {
	if len(projects) == 0 {
		return []string{"  Tidak ada proyek."}
	}

	lines := make([]string, 0, len(projects))
	for _, project := range projects {
		lines = append(lines, fmt.Sprintf("  - %s | %s | %s | %s",
			project.ProjectName,
			project.ClientName,
			project.Status,
			formatRupiah(project.Payment),
		))
	}
	return lines
}

func filterProjects(projects []Project, keyword string, field func(Project) string) []Project {
	cleanedKeyword := strings.ToLower(strings.TrimSpace(keyword))
	if cleanedKeyword == "" {
		return cloneProjects(projects)
	}

	var results []Project
	for _, project := range projects {
		if strings.Contains(strings.ToLower(field(project)), cleanedKeyword) {
			results = append(results, project)
		}
	}
	return results
}

func appendFormRunes(field int, current string, runes []rune) string {
	switch field {
	case 2:
		return formatDeadlineDigits(stripNonDigits(current) + digitsOnly(string(runes)))
	case 3:
		return stripNonDigits(current) + digitsOnly(string(runes))
	default:
		return current + string(runes)
	}
}

func backspaceFormField(field int, current string) string {
	if field == 2 {
		digits := stripNonDigits(current)
		return formatDeadlineDigits(dropLastRune(digits))
	}
	return dropLastRune(current)
}

func formatDeadlineDigits(digits string) string {
	if len(digits) > 8 {
		digits = digits[:8]
	}
	if len(digits) <= 4 {
		return digits
	}
	if len(digits) <= 6 {
		return digits[:4] + "-" + digits[4:]
	}
	return digits[:4] + "-" + digits[4:6] + "-" + digits[6:]
}

func stripNonDigits(value string) string {
	var builder strings.Builder
	for _, r := range value {
		if unicode.IsDigit(r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func digitsOnly(value string) string {
	return stripNonDigits(value)
}

func formatRupiah(amount int) string {
	sign := ""
	if amount < 0 {
		sign = "-"
		amount = -amount
	}

	digits := strconv.Itoa(amount)
	var parts []string
	for len(digits) > 3 {
		parts = append([]string{digits[len(digits)-3:]}, parts...)
		digits = digits[:len(digits)-3]
	}
	parts = append([]string{digits}, parts...)
	return "Rp" + sign + strings.Join(parts, ".")
}

func moveCursor(cursor, length, delta int) int {
	if length <= 0 {
		return 0
	}
	cursor += delta
	if cursor < 0 {
		return length - 1
	}
	if cursor >= length {
		return 0
	}
	return cursor
}

func clampCursor(cursor, length int) int {
	if length <= 0 {
		return 0
	}
	if cursor < 0 {
		return 0
	}
	if cursor >= length {
		return length - 1
	}
	return cursor
}

func indexOfVisibleProject(projects []Project, id int) int {
	for i, project := range projects {
		if project.ID == id {
			return i
		}
	}
	return 0
}

func statusIndex(status string) int {
	for i, option := range statusOptions {
		if option == status {
			return i
		}
	}
	return 0
}

func dropLastRune(value string) string {
	runes := []rune(value)
	if len(runes) == 0 {
		return ""
	}
	return string(runes[:len(runes)-1])
}

func truncateText(value string, maxLength int) string {
	if len([]rune(value)) <= maxLength {
		return value
	}
	if maxLength <= 3 {
		return string([]rune(value)[:maxLength])
	}
	runes := []rune(value)
	return string(runes[:maxLength-3]) + "..."
}

func windowStrings(lines []string, offset, rows int) []string {
	if len(lines) == 0 {
		return nil
	}
	if offset < 0 {
		offset = 0
	}
	if offset > len(lines) {
		offset = len(lines)
	}
	end := offset + rows
	if end > len(lines) {
		end = len(lines)
	}
	return lines[offset:end]
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
