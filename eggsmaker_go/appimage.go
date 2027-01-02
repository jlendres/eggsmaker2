package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

const appImageListName = "lista-appimage.txt"

type appImageItem struct {
	Path string
	Size int64
}

func discoverAppImages(home string) ([]appImageItem, error) {
	home = filepath.Clean(home)
	if home == "" || home == string(filepath.Separator) {
		return nil, fmt.Errorf("directorio de usuario no válido")
	}
	excluded := map[string]bool{
		".cache": true, ".config": true, ".local": true, ".var": true,
		".ssh": true, ".gnupg": true,
	}
	items := []appImageItem{}
	seen := map[string]bool{}

	err := filepath.WalkDir(home, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if path == home {
			return nil
		}
		relative, err := filepath.Rel(home, path)
		if err != nil {
			return nil
		}
		parts := strings.Split(relative, string(filepath.Separator))
		if len(parts) > 5 {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if len(parts) > 0 && excluded[parts[0]] {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(entry.Name()), ".appimage") {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		path = filepath.Clean(path)
		if seen[path] {
			return nil
		}
		seen[path] = true
		items = append(items, appImageItem{Path: path, Size: info.Size()})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Size == items[j].Size {
			return items[i].Path < items[j].Path
		}
		return items[i].Size > items[j].Size
	})
	return items, nil
}

func readAppImageList(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	paths := []string{}
	seen := map[string]bool{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		path := strings.TrimSpace(scanner.Text())
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		paths = append(paths, path)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return paths, nil
}

func writeAppImageList(path string, items []appImageItem) error {
	var data strings.Builder
	for _, item := range items {
		data.WriteString(item.Path)
		data.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(data.String()), 0644)
}

func safeAppImageRemoval(home, path string) bool {
	home, err := filepath.Abs(home)
	if err != nil {
		return false
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return false
	}
	relative, err := filepath.Rel(home, path)
	if err != nil || relative == "." || relative == ".." ||
		strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return false
	}
	info, err := os.Lstat(path)
	return err == nil &&
		info.Mode().IsRegular() &&
		strings.HasSuffix(strings.ToLower(info.Name()), ".appimage")
}

func removeAppImageDesktopIntegrations(home, appImagePath string) error {
	applicationsDir := filepath.Join(home, ".local", "share", "applications")
	entries, err := os.ReadDir(applicationsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var removalErrors []error
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".desktop") {
			continue
		}
		path := filepath.Join(applicationsDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			removalErrors = append(removalErrors, err)
			continue
		}
		if !strings.Contains(string(data), appImagePath) {
			continue
		}
		if err := os.Remove(path); err != nil {
			removalErrors = append(removalErrors, err)
		}
	}
	return errors.Join(removalErrors...)
}

func (s *AppState) showAppImageManager() {
	path := filepath.Join(s.TargetDir, appImageListName)
	contentLabel := widget.NewLabel(tr(s.Language, "Aplicaciones AppImage del usuario"))
	content := container.NewVBox(contentLabel)

	refresh := widget.NewButton(tr(s.Language, "Recopilar AppImages"), func() {
		go func() {
			items, err := discoverAppImages(s.RealHome)
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(err, s.Window)
					return
				}
				contentLabel.SetText(fmt.Sprintf(
					tr(s.Language, "Se encontraron %d AppImages."),
					len(items),
				))
			})
			if err != nil {
				return
			}
			if err := writeAppImageList(path, items); err != nil {
				fyne.Do(func() { dialog.ShowError(err, s.Window) })
				return
			}
			s.logf("\n[Gestor] AppImages recopiladas: %d\n", len(items))
		}()
	})

	removeAppImages := widget.NewButton(tr(s.Language, "Desinstalar AppImages"), func() {
		s.showAppImageRemoval(path)
	})
	openHome := widget.NewButton(tr(s.Language, "Abrir carpeta del usuario"), func() {
		if _, err := exec.LookPath("xdg-open"); err == nil {
			_ = exec.Command("xdg-open", s.RealHome).Start()
		}
	})
	content = container.NewVBox(contentLabel, refresh, removeAppImages, openHome)
	manager := dialog.NewCustom(tr(s.Language, "AppImages"), tr(s.Language, "Cerrar"), content, s.Window)
	manager.Resize(fyne.NewSize(560, 280))
	manager.Show()
}

func (s *AppState) showAppImageRemoval(listPath string) {
	paths, err := readAppImageList(listPath)
	if err != nil {
		dialog.ShowInformation(tr(s.Language, "AppImages"), tr(s.Language, "No existe la lista. Primero utilizá 'Recopilar AppImages'."), s.Window)
		return
	}
	if len(paths) == 0 {
		dialog.ShowInformation(tr(s.Language, "AppImages"), tr(s.Language, "No se encontraron AppImages."), s.Window)
		return
	}
	labels := make([]string, 0, len(paths))
	sizes := make(map[string]int64)
	pathByLabel := make(map[string]string)
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		sizes[path] = info.Size()
		label := filepath.Base(path) + "  •  " + formatBytes(info.Size()) + "  •  " + path
		labels = append(labels, label)
		pathByLabel[label] = path
	}
	checks := widget.NewCheckGroup(labels, nil)
	checks.Horizontal = false
	selectAll := widget.NewButton(tr(s.Language, "Seleccionar todos"), func() {
		checks.SetSelected(append([]string(nil), labels...))
	})
	selectNone := widget.NewButton(tr(s.Language, "Deseleccionar todos"), func() {
		checks.SetSelected(nil)
	})
	recoverable := widget.NewLabel(formatBytes(0))
	updateRecoverable := func() {
		var total int64
		for _, label := range checks.Selected {
			if path := pathByLabel[label]; path != "" {
				total += sizes[path]
			}
		}
		recoverable.SetText(tr(s.Language, "Espacio recuperable: ") + formatBytes(total))
	}
	checks.OnChanged = func(selected []string) {
		updateRecoverable()
	}
	content := container.NewBorder(
		container.NewVBox(
			widget.NewLabel(tr(s.Language, "Seleccioná las AppImages que querés desinstalar:")),
			container.NewHBox(selectAll, selectNone),
			recoverable,
		),
		nil, nil, nil,
		container.NewScroll(checks),
	)
	listDialog := dialog.NewCustomConfirm(
		tr(s.Language, "AppImages"),
		tr(s.Language, "Desinstalar seleccionadas"),
		tr(s.Language, "Cancelar"),
		content,
		func(ok bool) {
			if !ok || len(checks.Selected) == 0 {
				return
			}
			selectedPaths := make([]string, 0, len(checks.Selected))
			for _, label := range checks.Selected {
				if path := pathByLabel[label]; path != "" {
					selectedPaths = append(selectedPaths, path)
				}
			}
			s.showConfirmNoDefault(
				tr(s.Language, "Confirmar desinstalación"),
				fmt.Sprintf(tr(s.Language, "Se eliminarán %d AppImages seleccionadas. ¿Continuar?"), len(selectedPaths)),
				func(confirmed bool) {
					if !confirmed {
						return
					}
					go func() {
						var removed int64
						var failures []error
						for _, path := range selectedPaths {
							if !safeAppImageRemoval(s.RealHome, path) {
								failures = append(failures, fmt.Errorf("ruta no válida: %s", path))
								continue
							}
							info, err := os.Stat(path)
							if err == nil {
								removed += info.Size()
							}
							if err := os.Remove(path); err != nil {
								failures = append(failures, err)
								continue
							}
							if err := removeAppImageDesktopIntegrations(s.RealHome, path); err != nil {
								failures = append(failures, err)
							}
						}
						fyne.Do(func() {
							message := tr(s.Language, "Desinstalación finalizada. Espacio recuperado: ") + formatBytes(removed)
							if len(failures) > 0 {
								message += "\n" + tr(s.Language, "Algunos elementos no pudieron eliminarse.")
							}
							dialog.ShowInformation(tr(s.Language, "AppImages"), message, s.Window)
						})
					}()
				},
			)
		},
		s.Window,
	)
	listDialog.Resize(fyne.NewSize(900, 620))
	listDialog.Show()
}
