package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

const configCleanerAgeDays = 180

type cleanCandidate struct {
	Path      string
	Size      int64
	ModTime   time.Time
	Location  string
	Status    string
	Category  string
	linkedApp string
	installed bool
}

func formatCleanAge(modTime time.Time, now time.Time) string {
	days := int(now.Sub(modTime).Hours() / 24)
	if days < 1 {
		days = 1
	}
	return fmt.Sprintf("%d días", days)
}

func dirSize(path string) (int64, error) {
	var size int64
	const maxFiles = 50000
	files := 0
	err := filepath.WalkDir(path, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		size += info.Size()
		files++
		if files >= maxFiles {
			return fs.SkipAll
		}
		return nil
	})
	return size, err
}

func normalizeAppName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.NewReplacer("-", "", "_", "", ".", "", " ", "").Replace(name)
}

func isInstalledApp(name string, installed map[string]bool) bool {
	candidate := normalizeAppName(name)
	if candidate == "" {
		return false
	}
	if installed[candidate] {
		return true
	}
	for packageName := range installed {
		if len(packageName) >= 5 && (strings.Contains(packageName, candidate) || strings.Contains(candidate, packageName)) {
			return true
		}
	}
	return false
}

func collectInstalledApps(ctx context.Context, distro DistroFamily) (map[string]bool, map[string]bool) {
	native := map[string]bool{}
	flatpak := map[string]bool{}

	var cmd *exec.Cmd
	if distro == DistroArch {
		cmd = exec.CommandContext(ctx, "pacman", "-Qq")
	} else {
		cmd = exec.CommandContext(ctx, "dpkg-query", "-W", "-f=${binary:Package}\n")
	}

	if output, err := cmd.Output(); err == nil {
		for _, line := range strings.Fields(string(output)) {
			native[normalizeAppName(line)] = true
		}
	}

	if output, err := exec.CommandContext(ctx, "flatpak", "list", "--app", "--columns=application").Output(); err == nil {
		for _, line := range strings.Fields(string(output)) {
			flatpak[normalizeAppName(line)] = true
		}
	}
	return native, flatpak
}

func scanConfigCleanerStaged(home string, distro DistroFamily, onStage func(string)) ([]cleanCandidate, error) {
	return scanConfigCleanerWithContext(context.Background(), home, distro, onStage)
}

func scanUninstalledConfigs(ctx context.Context, home string, distro DistroFamily, onStage func(string)) ([]cleanCandidate, error) {
	home = filepath.Clean(home)
	if onStage != nil {
		onStage("Buscando aplicaciones desinstaladas...")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	native, flatpak := collectInstalledApps(ctx, distro)
	now := time.Now()
	candidates := []cleanCandidate{}
	roots := []struct {
		path, location, kind string
	}{
		{filepath.Join(home, ".config"), ".config", "native"},
		{filepath.Join(home, ".var", "app"), ".var/app", "flatpak"},
	}
	for _, root := range roots {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		entries, err := os.ReadDir(root.path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			path := filepath.Join(root.path, entry.Name())
			if candidate, ok := scanCleanCandidate(path, root.location, root.kind, now, native, flatpak); ok {
				candidate.Category = "not_installed"
				candidates = append(candidates, candidate)
			}
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Size > candidates[j].Size
	})
	return candidates, nil
}

func scanOldUserFolders(ctx context.Context, home string, onStage func(string)) ([]cleanCandidate, error) {
	home = filepath.Clean(home)
	if onStage != nil {
		onStage("Listando carpetas del usuario...")
	}
	protected := map[string]bool{
		".config": true, ".cache": true, ".local": true, ".var": true,
		".ssh": true, ".gnupg": true, ".mozilla": true, ".thunderbird": true,
	}
	now := time.Now()
	cutoff := now.Add(-configCleanerAgeDays * 24 * time.Hour)
	entries, err := os.ReadDir(home)
	if err != nil {
		return nil, err
	}
	candidates := []cleanCandidate{}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !entry.IsDir() || protected[entry.Name()] {
			continue
		}
		path := filepath.Join(home, entry.Name())
		info, err := os.Lstat(path)
		if err != nil || info.ModTime().After(cutoff) {
			continue
		}
		if onStage != nil {
			onStage("Calculando: " + entry.Name())
		}
		size, err := dirSize(path)
		if err != nil || size == 0 {
			continue
		}
		candidates = append(candidates, cleanCandidate{
			Path: path, Size: size, ModTime: info.ModTime(),
			Location: "Carpeta del usuario", Status: "Contenido antiguo",
			Category: "files", linkedApp: entry.Name(),
		})
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Size > candidates[j].Size
	})
	return candidates, nil
}

func isPseudoMount(fstype, target string) bool {
	switch fstype {
	case "proc", "sysfs", "devtmpfs", "devpts", "tmpfs", "cgroup", "cgroup2",
		"securityfs", "pstore", "efivarfs", "bpf", "debugfs", "tracefs",
		"mqueue", "hugetlbfs", "configfs", "fusectl", "autofs", "squashfs":
		return true
	}
	protected := []string{"/", "/boot", "/proc", "/sys", "/dev", "/run", "/tmp", "/var"}
	for _, prefix := range protected {
		if target == prefix || strings.HasPrefix(target, prefix+"/") {
			return true
		}
	}
	return false
}

func mountedPartitions() []string {
	data, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return nil
	}
	mounts := []string{}
	seen := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		target := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n").Replace(fields[1])
		fstype := fields[2]
		if isPseudoMount(fstype, target) || seen[target] {
			continue
		}
		info, err := os.Stat(target)
		if err == nil && info.IsDir() {
			seen[target] = true
			mounts = append(mounts, target)
		}
	}
	sort.Strings(mounts)
	return mounts
}

func listVisibleUserFolders(home string) ([]cleanCandidate, error) {
	entries, err := os.ReadDir(home)
	if err != nil {
		return nil, err
	}
	protected := map[string]bool{
		".config": true, ".cache": true, ".local": true, ".var": true,
		".ssh": true, ".gnupg": true, ".mozilla": true, ".thunderbird": true,
	}
	folders := []cleanCandidate{}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") || protected[entry.Name()] {
			continue
		}
		path := filepath.Join(home, entry.Name())
		info, err := os.Lstat(path)
		if err != nil {
			continue
		}
		size, _ := dirSize(path)
		folders = append(folders, cleanCandidate{
			Path: path, Size: size, ModTime: info.ModTime(),
			Location: "Carpeta del usuario", Status: "Sin analizar",
			Category: "folder", linkedApp: entry.Name(),
		})
	}
	sort.Slice(folders, func(i, j int) bool {
		return folders[i].Size > folders[j].Size
	})
	for _, mount := range mountedPartitions() {
		info, err := os.Lstat(mount)
		if err != nil {
			continue
		}
		size, _ := dirSize(mount)
		folders = append(folders, cleanCandidate{
			Path: mount, Size: size, ModTime: info.ModTime(),
			Location: "Partición montada", Status: "Sin analizar",
			Category: "mounted", linkedApp: mount,
		})
	}
	sort.Slice(folders, func(i, j int) bool {
		return folders[i].Size > folders[j].Size
	})
	return folders, nil
}

func scanOldFilesInFolder(ctx context.Context, folder string) ([]cleanCandidate, error) {
	cutoff := time.Now().Add(-configCleanerAgeDays * 24 * time.Hour)
	candidates := []cleanCandidate{}
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 || entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil || info.ModTime().After(cutoff) || info.Size() == 0 {
			return nil
		}
		candidates = append(candidates, cleanCandidate{
			Path: path, Size: info.Size(), ModTime: info.ModTime(),
			Location: filepath.Base(folder), Status: "Archivo antiguo",
			Category: "files", linkedApp: entry.Name(),
		})
		if len(candidates) >= 5000 {
			return fs.SkipAll
		}
		return nil
	})
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Size > candidates[j].Size
	})
	return candidates, err
}

func scanCleanCandidate(path, location, kind string, now time.Time, native, flatpak map[string]bool) (cleanCandidate, bool) {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		return cleanCandidate{}, false
	}
	cutoff := now.Add(-configCleanerAgeDays * 24 * time.Hour)
	if info.ModTime().After(cutoff) {
		return cleanCandidate{}, false
	}

	size, err := dirSize(path)
	if err != nil || size == 0 {
		return cleanCandidate{}, false
	}

	name := filepath.Base(path)
	var status string
	var linkedApp string
	installed := false
	if kind == "flatpak" {
		linkedApp = name
		installed = flatpak[normalizeAppName(name)]
	} else {
		linkedApp = name
		installed = isInstalledApp(name, native)
	}
	if installed {
		return cleanCandidate{}, false
	}
	status = "Aplicación desinstalada"
	if kind == "flatpak" {
		status = "Flatpak no instalado"
	}

	return cleanCandidate{
		Path: path, Size: size, ModTime: info.ModTime(), Location: location,
		Status: status,
		Category: func() string {
			if installed {
				return "installed"
			}
			return "not_installed"
		}(),
		linkedApp: linkedApp, installed: installed,
	}, true
}

func scanConfigCleaner(home string, distro DistroFamily) ([]cleanCandidate, error) {
	return scanConfigCleanerWithStage(home, distro, nil)
}

func scanConfigCleanerWithStage(home string, distro DistroFamily, onStage func(string)) ([]cleanCandidate, error) {
	return scanConfigCleanerWithContext(context.Background(), home, distro, onStage)
}

func scanConfigCleanerWithContext(ctx context.Context, home string, distro DistroFamily, onStage func(string)) ([]cleanCandidate, error) {
	home = filepath.Clean(home)
	if home == "" || home == string(filepath.Separator) {
		return nil, fmt.Errorf("directorio de usuario no válido")
	}
	if onStage != nil {
		onStage("Buscando aplicaciones desinstaladas...")
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	native, flatpak := collectInstalledApps(ctx, distro)
	now := time.Now()
	candidates := []cleanCandidate{}

	roots := []struct {
		path     string
		location string
		kind     string
	}{
		{filepath.Join(home, ".config"), ".config", "native"},
		{filepath.Join(home, ".var", "app"), ".var/app", "flatpak"},
	}
	if onStage != nil {
		onStage("Revisando configuraciones de aplicaciones desinstaladas...")
	}
	for _, root := range roots {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		entries, err := os.ReadDir(root.path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			path := filepath.Join(root.path, entry.Name())
			if candidate, ok := scanCleanCandidate(path, root.location, root.kind, now, native, flatpak); ok {
				candidates = append(candidates, candidate)
			}
		}
	}

	excludedFirstLevel := map[string]bool{
		".config": true, ".cache": true, ".local": true, ".var": true,
		".ssh": true, ".gnupg": true, ".mozilla": true, ".thunderbird": true,
	}
	if onStage != nil {
		onStage("Rastreando carpetas y archivos antiguos...")
	}
	cutoff := now.Add(-configCleanerAgeDays * 24 * time.Hour)
	topEntries, topErr := os.ReadDir(home)
	if topErr == nil {
		for _, entry := range topEntries {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if entry.IsDir() && !excludedFirstLevel[entry.Name()] {
				path := filepath.Join(home, entry.Name())
				if candidate, ok := scanCleanCandidate(path, "Inicio", "native", now, native, flatpak); ok {
					candidates = append(candidates, candidate)
				}
			}
		}
	}
	walkErr := filepath.WalkDir(home, func(path string, entry fs.DirEntry, walkErr error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if walkErr != nil {
			return nil
		}
		if path == home {
			return nil
		}
		relative, relErr := filepath.Rel(home, path)
		if relErr != nil {
			return nil
		}
		first := strings.Split(relative, string(filepath.Separator))[0]
		if entry.IsDir() && excludedFirstLevel[first] {
			return filepath.SkipDir
		}
		depth := len(strings.Split(relative, string(filepath.Separator)))
		if entry.IsDir() && depth > 5 {
			return filepath.SkipDir
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		info, infoErr := entry.Info()
		if infoErr != nil || info.Size() == 0 || info.ModTime().After(cutoff) {
			return nil
		}
		if len(candidates) >= 5000 {
			return fs.SkipAll
		}
		name := entry.Name()
		candidate := cleanCandidate{
			Path: path, Size: info.Size(), ModTime: info.ModTime(), Location: "Archivo en Inicio",
			Status: "Archivo antiguo", Category: "files", linkedApp: name,
		}
		candidates = append(candidates, candidate)
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Size == candidates[j].Size {
			return candidates[i].Path < candidates[j].Path
		}
		return candidates[i].Size > candidates[j].Size
	})
	return candidates, nil
}

func safeCleanRemoval(home, path string) bool {
	home, err := filepath.Abs(home)
	if err != nil {
		return false
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return false
	}
	relative, err := filepath.Rel(home, path)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return false
	}
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink == 0
}

func safeCleanRemovalWithinRoots(roots []string, path string) bool {
	path, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		return false
	}
	for _, root := range roots {
		root, err = filepath.Abs(root)
		if err != nil {
			continue
		}
		relative, err := filepath.Rel(root, path)
		if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func removeOldFilesUnderFolder(root string, cutoff time.Time) (int64, error) {
	var removed int64
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil || info.ModTime().After(cutoff) {
			return nil
		}
		if err := os.Remove(path); err != nil {
			return err
		}
		removed += info.Size()
		return nil
	})
	return removed, err
}

func (s *AppState) showConfigCleaner() {
	appSwitch := widget.NewCheck(tr(s.Language, "Aplicaciones desinstaladas"), nil)
	filesSwitch := widget.NewCheck(tr(s.Language, "Depurar archivos de carpetas del usuario"), nil)
	appSwitch.OnChanged = func(checked bool) {
		if checked {
			filesSwitch.SetChecked(false)
		}
	}
	filesSwitch.OnChanged = func(checked bool) {
		if checked {
			appSwitch.SetChecked(false)
		}
	}
	menuContent := container.NewVBox(
		widget.NewLabel(tr(s.Language, "Elegí qué proceso ejecutar:")),
		appSwitch,
		filesSwitch,
	)
	menuDialog := dialog.NewCustomConfirm(
		"ConfigCleaner",
		"Analizar",
		"Cancelar",
		menuContent,
		func(accepted bool) {
			if !accepted {
				return
			}
			if appSwitch.Checked {
				s.showConfigCleanerMode("apps")
			} else if filesSwitch.Checked {
				s.showConfigCleanerMode("files")
			} else {
				dialog.ShowInformation("ConfigCleaner", tr(s.Language, "Seleccioná una opción antes de continuar."), s.Window)
			}
		},
		s.Window,
	)
	menuDialog.Resize(fyne.NewSize(560, 280))
	menuDialog.Show()
}

func (s *AppState) showUserFolderPicker() {
	folders, err := listVisibleUserFolders(s.RealHome)
	if err != nil {
		dialog.ShowError(err, s.Window)
		return
	}
	if len(folders) == 0 {
		dialog.ShowInformation("ConfigCleaner", tr(s.Language, "No hay carpetas visibles del usuario."), s.Window)
		return
	}

	checks := make([]*widget.Check, 0, len(folders))
	selected := map[string]bool{}
	rows := make([]fyne.CanvasObject, 0, len(folders))
	for _, folder := range folders {
		folder := folder
		check := widget.NewCheck(folder.Location+"  •  "+folder.Path+"\n"+formatBytes(folder.Size), func(checked bool) {
			selected[folder.Path] = checked
		})
		checks = append(checks, check)
		rows = append(rows, check)
	}
	selectAll := widget.NewButton(tr(s.Language, "Seleccionar todos"), func() {
		for i, check := range checks {
			check.SetChecked(true)
			selected[folders[i].Path] = true
		}
	})
	selectNone := widget.NewButton(tr(s.Language, "Deseleccionar todos"), func() {
		for i, check := range checks {
			check.SetChecked(false)
			selected[folders[i].Path] = false
		}
	})
	content := container.NewBorder(
		container.NewVBox(
			widget.NewLabel(tr(s.Language, "Elegí las carpetas que querés inspeccionar:")),
			container.NewHBox(selectAll, selectNone),
		),
		nil, nil, nil,
		container.NewVScroll(container.NewVBox(rows...)),
	)
	picker := dialog.NewCustomConfirm(
		"ConfigCleaner - Carpetas",
		"Analizar carpetas",
		tr(s.Language, "Cancelar"),
		content,
		func(proceed bool) {
			if !proceed {
				return
			}
			picked := []string{}
			for _, folder := range folders {
				if selected[folder.Path] {
					picked = append(picked, folder.Path)
				}
			}
			if len(picked) == 0 {
				dialog.ShowInformation("ConfigCleaner", tr(s.Language, "No hay carpetas seleccionadas."), s.Window)
				return
			}
			s.showOldFilesInFolders(picked)
		},
		s.Window,
	)
	picker.Resize(fyne.NewSize(760, 540))
	picker.Show()
}

func (s *AppState) showOldFilesInFolders(folders []string) {
	progressLabel := widget.NewLabel(tr(s.Language, "Buscando archivos antiguos..."))
	progressBar := widget.NewProgressBarInfinite()
	progressBar.Start()
	progressDialog := dialog.NewCustomWithoutButtons("ConfigCleaner", container.NewVBox(progressLabel, progressBar), s.Window)
	progressDialog.Resize(fyne.NewSize(460, 180))
	progressDialog.Show()

	go func() {
		candidates := []cleanCandidate{}
		var scanErr error
		for _, folder := range folders {
			fyne.Do(func() { progressLabel.SetText("Revisando " + filepath.Base(folder)) })
			found, err := scanOldFilesInFolder(context.Background(), folder)
			if err != nil {
				scanErr = err
				break
			}
			candidates = append(candidates, found...)
		}
		sort.Slice(candidates, func(i, j int) bool {
			return candidates[i].Size > candidates[j].Size
		})
		fyne.Do(func() {
			progressBar.Stop()
			progressDialog.Hide()
			if scanErr != nil {
				dialog.ShowError(scanErr, s.Window)
				return
			}
			if len(candidates) == 0 {
				dialog.ShowInformation("ConfigCleaner", tr(s.Language, "No se encontraron archivos antiguos en las carpetas seleccionadas."), s.Window)
				return
			}
			s.showOldFileCandidates(candidates, folders)
		})
	}()
}

func (s *AppState) showOldFileCandidates(candidates []cleanCandidate, allowedRoots []string) {
	selected := map[string]bool{}
	checks := make([]*widget.Check, 0, len(candidates))
	rows := make([]fyne.CanvasObject, 0, len(candidates))
	recoverable := widget.NewLabel(tr(s.Language, "Espacio recuperable: ") + formatBytes(0))

	updateRecoverable := func() {
		var total int64
		for _, candidate := range candidates {
			if selected[candidate.Path] {
				total += candidate.Size
			}
		}
		recoverable.SetText(tr(s.Language, "Espacio recuperable: ") + formatBytes(total))
	}
	for _, candidate := range candidates {
		candidate := candidate
		check := widget.NewCheck(
			candidate.Path+"\n"+formatBytes(candidate.Size)+"  •  "+formatCleanAge(candidate.ModTime, time.Now()),
			func(checked bool) {
				selected[candidate.Path] = checked
				updateRecoverable()
			},
		)
		checks = append(checks, check)
		rows = append(rows, check)
	}
	selectAll := widget.NewButton(tr(s.Language, "Seleccionar todos"), func() {
		for i, check := range checks {
			check.SetChecked(true)
			selected[candidates[i].Path] = true
		}
		updateRecoverable()
	})
	selectNone := widget.NewButton(tr(s.Language, "Deseleccionar todos"), func() {
		for i, check := range checks {
			check.SetChecked(false)
			selected[candidates[i].Path] = false
		}
		updateRecoverable()
	})
	content := container.NewBorder(
		container.NewVBox(
			widget.NewLabel(tr(s.Language, "Archivos antiguos de las carpetas seleccionadas:")),
			container.NewHBox(selectAll, selectNone),
			recoverable,
		),
		nil, nil, nil,
		container.NewVScroll(container.NewVBox(rows...)),
	)
	filesDialog := dialog.NewCustomConfirm(
		"ConfigCleaner - Archivos",
		"Eliminar seleccionados",
		tr(s.Language, "Cancelar"),
		content,
		func(proceed bool) {
			if !proceed {
				return
			}
			paths := []string{}
			for _, candidate := range candidates {
				if selected[candidate.Path] {
					paths = append(paths, candidate.Path)
				}
			}
			if len(paths) == 0 {
				dialog.ShowInformation("ConfigCleaner", tr(s.Language, "No hay archivos seleccionados."), s.Window)
				return
			}
			s.showConfirmNoDefault(
				"Confirmar limpieza",
				fmt.Sprintf(tr(s.Language, "Se eliminarán %d archivos antiguos. ¿Continuar?"), len(paths)),
				func(confirmed bool) {
					if !confirmed {
						return
					}
					go func() {
						var removed int64
						for _, path := range paths {
							if !safeCleanRemovalWithinRoots(allowedRoots, path) {
								continue
							}
							for _, candidate := range candidates {
								if candidate.Path == path {
									removed += candidate.Size
									break
								}
							}
							_ = os.Remove(path)
						}
						fyne.Do(func() {
							dialog.ShowInformation(
								"ConfigCleaner",
								"Limpieza finalizada. Espacio recuperado: "+formatBytes(removed),
								s.Window,
							)
						})
					}()
				},
			)
		},
		s.Window,
	)
	filesDialog.Resize(fyne.NewSize(900, 620))
	filesDialog.Show()
}

func (s *AppState) showConfigCleanerMode(mode string) {
	if mode == "files" {
		s.showUserFolderPicker()
		return
	}
	progressLabel := widget.NewLabel(tr(s.Language, "Iniciando análisis..."))
	progressBar := widget.NewProgressBarInfinite()
	progressBar.Start()
	var cancelled atomic.Bool
	cancelCtx, cancelScan := context.WithCancel(context.Background())
	cancelButton := widget.NewButton(tr(s.Language, "Cancelar"), func() {
		cancelled.Store(true)
		cancelScan()
		progressLabel.SetText(tr(s.Language, "Cancelando análisis..."))
	})
	progressContent := container.NewVBox(
		progressLabel,
		progressBar,
		container.NewHBox(layout.NewSpacer(), cancelButton),
	)
	progressDialog := dialog.NewCustomWithoutButtons(tr(s.Language, "ConfigCleaner"), progressContent, s.Window)
	progressDialog.Resize(fyne.NewSize(460, 220))
	progressDialog.Show()
	go func() {
		var candidates []cleanCandidate
		var err error
		if mode == "apps" {
			candidates, err = scanUninstalledConfigs(cancelCtx, s.RealHome, s.Distro, func(stage string) {
				fyne.Do(func() { progressLabel.SetText(tr(s.Language, stage)) })
			})
		} else {
			candidates, err = scanOldUserFolders(cancelCtx, s.RealHome, func(stage string) {
				fyne.Do(func() { progressLabel.SetText(tr(s.Language, stage)) })
			})
		}
		fyne.Do(func() {
			progressBar.Stop()
			progressDialog.Hide()
			if cancelled.Load() {
				return
			}
			if err != nil {
				dialog.ShowError(err, s.Window)
				return
			}
			if len(candidates) == 0 {
				message := "No se encontraron aplicaciones desinstaladas antiguas."
				if mode == "files" {
					message = "No se encontraron carpetas del usuario antiguas."
				}
				dialog.ShowInformation(tr(s.Language, "ConfigCleaner"), tr(s.Language, message), s.Window)
				return
			}

			now := time.Now()
			selected := map[string]bool{}
			checks := make([]*widget.Check, 0, len(candidates))
			checkPaths := make([]string, 0, len(candidates))
			recoverable := widget.NewLabel(formatBytes(0))

			updateRecoverable := func() {
				var total int64
				for _, candidate := range candidates {
					if selected[candidate.Path] {
						total += candidate.Size
					}
				}
				recoverable.SetText(tr(s.Language, "Espacio recuperable: ") + formatBytes(total))
			}

			sections := map[string][]cleanCandidate{
				"not_installed": {},
				"files":         {},
			}
			for _, candidate := range candidates {
				category := candidate.Category
				if category == "" {
					category = "not_installed"
				}
				sections[category] = append(sections[category], candidate)
			}

			addSection := func(title string, sectionCandidates []cleanCandidate) []fyne.CanvasObject {
				objects := []fyne.CanvasObject{}
				if len(sectionCandidates) == 0 {
					return objects
				}
				objects = append(objects, widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
				for _, candidate := range sectionCandidates {
					candidate := candidate
					text := fmt.Sprintf("%s  •  %s  •  %s  •  %s",
						formatBytes(candidate.Size),
						candidate.Location,
						formatCleanAge(candidate.ModTime, now),
						candidate.Status)
					check := widget.NewCheck(text, func(checked bool) {
						selected[candidate.Path] = checked
						updateRecoverable()
					})
					check.Text = candidate.Path + "\n" + text
					check.Refresh()
					checks = append(checks, check)
					checkPaths = append(checkPaths, candidate.Path)
					objects = append(objects, check)
				}
				return objects
			}

			selectAll := widget.NewButton(tr(s.Language, "Seleccionar todos"), func() {
				for i, check := range checks {
					check.SetChecked(true)
					selected[checkPaths[i]] = true
				}
				updateRecoverable()
			})
			selectNone := widget.NewButton(tr(s.Language, "Deseleccionar todos"), func() {
				for i, check := range checks {
					check.SetChecked(false)
					selected[checkPaths[i]] = false
				}
				updateRecoverable()
			})
			controls := container.NewHBox(selectAll, selectNone)
			sectionObjects := []fyne.CanvasObject{}
			sectionObjects = append(sectionObjects, addSection(tr(s.Language, "Aplicaciones desinstaladas"), sections["not_installed"])...)
			sectionObjects = append(sectionObjects, addSection(tr(s.Language, "Archivos antiguos dentro del usuario"), sections["files"])...)
			content := container.NewBorder(
				container.NewVBox(
					widget.NewLabel(tr(s.Language, "Sólo se muestran elementos sin cambios durante más de 180 días.")),
					controls,
					recoverable,
				),
				nil, nil, nil,
				container.NewVScroll(container.NewVBox(sectionObjects...)),
			)

			cleanDialog := dialog.NewCustomConfirm(
				tr(s.Language, "ConfigCleaner"),
				tr(s.Language, "Proceder"),
				tr(s.Language, "Cancelar"),
				content,
				func(proceed bool) {
					if !proceed {
						return
					}
					paths := make([]string, 0)
					for _, candidate := range candidates {
						if selected[candidate.Path] {
							paths = append(paths, candidate.Path)
						}
					}
					if len(paths) == 0 {
						dialog.ShowInformation(tr(s.Language, "ConfigCleaner"), tr(s.Language, "No hay elementos seleccionados."), s.Window)
						return
					}
					s.showConfirmNoDefault(
						tr(s.Language, "Confirmar limpieza"),
						fmt.Sprintf(tr(s.Language, "Se eliminarán %d elementos seleccionados. ¿Continuar?"), len(paths)),
						func(confirmed bool) {
							if !confirmed {
								return
							}
							go func() {
								var removed int64
								var removalErrors []string
								for _, path := range paths {
									if !safeCleanRemoval(s.RealHome, path) {
										removalErrors = append(removalErrors, path)
										continue
									}
									var candidateSize int64
									isFolderCleanup := false
									for _, candidate := range candidates {
										if candidate.Path == path {
											candidateSize = candidate.Size
											isFolderCleanup = candidate.Category == "files" && candidate.Location == "Carpeta del usuario"
											break
										}
									}
									var err error
									if isFolderCleanup {
										cutoff := time.Now().Add(-configCleanerAgeDays * 24 * time.Hour)
										candidateSize, err = removeOldFilesUnderFolder(path, cutoff)
									} else {
										err = os.RemoveAll(path)
									}
									if err != nil {
										removalErrors = append(removalErrors, path+": "+err.Error())
									} else {
										removed += candidateSize
									}
								}
								fyne.Do(func() {
									message := tr(s.Language, "Limpieza finalizada. Espacio recuperado: ") + formatBytes(removed)
									if len(removalErrors) > 0 {
										message += "\n" + tr(s.Language, "No se pudieron eliminar algunos elementos.")
									}
									dialog.ShowInformation(tr(s.Language, "ConfigCleaner"), message, s.Window)
									s.logf("\n[ConfigCleaner] Espacio calculado recuperado: %s\n", formatBytes(removed))
								})
							}()
						},
					)
				},
				s.Window,
			)
			cleanDialog.Resize(fyne.NewSize(900, 620))
			cleanDialog.Show()
		})
	}()
}
