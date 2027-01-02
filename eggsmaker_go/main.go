package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

const AppVersion = "2027.1.3"

type DistroFamily string

const (
	DistroArch    DistroFamily = "arch"
	DistroDebian  DistroFamily = "debian"
	DistroUnknown DistroFamily = "unknown"
)

type AppState struct {
	Distro       DistroFamily
	DistroName   string
	EggsVersion  string
	EggsPath     string
	RealUser     string
	RealHome     string
	HostName     string
	TargetDir    string
	Window       fyne.Window
	Language     string
	Log          *LogView
	Appearance   appearanceSettings
	themeRefresh []func()
	ISOSkel      bool
	ISOClone     bool
	ISOSystem    bool
	StatusLabel  *widget.Label
}

func (s *AppState) setISOCloneSelection(selected bool) {
	s.ISOClone = selected
	if selected {
		s.ISOSystem = false
	}
}

func (s *AppState) setISOSystemSelection(selected bool) {
	s.ISOSystem = selected
	if selected {
		s.ISOClone = false
	}
}

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Printf("Eggsmaker Go %s\n", AppVersion)
		return
	}
	state := &AppState{}
	state.detectDistro()
	state.initUserAndPaths()
	state.validateEnvironment()

	application := app.NewWithID("org.eggsmaker.go")
	state.Language = application.Preferences().StringWithFallback("language", "es")
	if !validLanguage(state.Language) {
		state.Language = "es"
	}
	state.Appearance = loadAppearance(application.Preferences())
	application.Settings().SetTheme(newEggsmakerTheme(state.Appearance))
	state.Window = application.NewWindow("Eggsmaker Go - v" + AppVersion)
	state.buildGUI(application)
}

func (s *AppState) detectDistro() {
	s.Distro = DistroUnknown
	f, err := os.Open("/etc/os-release")
	if err == nil {
		defer f.Close()
		values := map[string]string{}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := scanner.Text()
			key, value, ok := strings.Cut(line, "=")
			if ok {
				values[key] = strings.Trim(strings.Trim(value, `"`), `'`)
			}
		}
		s.DistroName = values["PRETTY_NAME"]
		check := strings.ToLower(values["ID"] + " " + values["ID_LIKE"])
		if regexp.MustCompile(`(^|[[:space:]])(arch|archlinux|cachyos|endeavouros|manjaro|garuda|arcolinux|artix|archcraft)([[:space:]]|$)`).MatchString(check) {
			s.Distro = DistroArch
		} else if regexp.MustCompile(`(^|[[:space:]])(debian|ubuntu|linuxmint|mint|pop|biglinux|kali|mx|zorin|elementary|neon|raspbian|deepin)([[:space:]]|$)`).MatchString(check) {
			s.Distro = DistroDebian
		}
	}
	if s.Distro == DistroUnknown {
		if _, err := exec.LookPath("pacman"); err == nil {
			s.Distro = DistroArch
		} else if _, err := exec.LookPath("apt-get"); err == nil {
			s.Distro = DistroDebian
		}
	}
	if s.DistroName == "" {
		s.DistroName = string(s.Distro)
	}
}

func (s *AppState) initUserAndPaths() {
	// La GUI se ejecuta como usuario normal; SUDO_USER permite conservar el
	// destino correcto si, excepcionalmente, se inició desde sudo.
	s.RealUser = os.Getenv("SUDO_USER")
	if s.RealUser == "" {
		s.RealUser = os.Getenv("USER")
	}
	home := os.Getenv("HOME")
	if os.Geteuid() == 0 && s.RealUser != "" {
		if out, err := exec.Command("getent", "passwd", s.RealUser).Output(); err == nil {
			fields := strings.Split(strings.TrimSpace(string(out)), ":")
			if len(fields) > 5 {
				home = fields[5]
			}
		}
	}
	if home == "" {
		home = filepath.Join("/home", s.RealUser)
	}
	s.RealHome = home
	s.HostName, _ = os.Hostname()
	s.TargetDir = filepath.Join(s.RealHome, s.HostName+"-pak")
	if err := os.MkdirAll(s.TargetDir, 0755); err != nil {
		s.TargetDir = os.TempDir()
	}
}

func (s *AppState) validateEnvironment() {
	s.EggsPath = ""
	s.EggsVersion = ""
	eggsPath, pathErr := exec.LookPath("eggs")
	if pathErr != nil {
		s.EggsVersion = "no instalado"
		return
	}
	s.EggsPath = eggsPath
	out, err := exec.Command(eggsPath, "--version").CombinedOutput()
	if err == nil {
		fields := strings.Fields(string(out))
		if len(fields) > 0 {
			s.EggsVersion = fields[len(fields)-1]
		}
	}
	if s.EggsVersion == "" {
		s.EggsVersion = "desconocida"
	}
}

func (s *AppState) logf(format string, args ...any) {
	if s.Log != nil {
		s.Log.Append(fmt.Sprintf(format, args...))
	}
}

func (s *AppState) refreshVersionStatus() {
	if s.StatusLabel == nil {
		return
	}
	statusText := fmt.Sprintf(tr(s.Language, "Penguins Eggs: %s   |   Distribución: %s"), s.EggsVersion, s.DistroName)
	if _, err := exec.LookPath("eggs"); err != nil {
		statusText += tr(s.Language, "   |   ADVERTENCIA: eggs no está instalado")
	}
	s.StatusLabel.SetText(statusText)
	s.StatusLabel.Refresh()
}
