package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScanConfigCleanerFindsOldConfigAndSortsBySize(t *testing.T) {
	home := t.TempDir()
	config := filepath.Join(home, ".config")
	if err := os.MkdirAll(filepath.Join(config, "small-app"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(config, "large-app"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "small-app", "cache"), []byte("123"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "large-app", "cache"), []byte("1234567890"), 0644); err != nil {
		t.Fatal(err)
	}

	old := time.Now().Add(-365 * 24 * time.Hour)
	for _, path := range []string{
		filepath.Join(config, "small-app"),
		filepath.Join(config, "large-app"),
	} {
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
	}

	candidates, err := scanConfigCleaner(home, DistroUnknown)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) < 2 {
		t.Fatalf("scan found %d candidates, want at least 2", len(candidates))
	}
	if candidates[0].Size < candidates[1].Size {
		t.Fatalf("candidates are not sorted by size: %d before %d", candidates[0].Size, candidates[1].Size)
	}
}

func TestScanConfigCleanerIgnoresRecentConfig(t *testing.T) {
	home := t.TempDir()
	config := filepath.Join(home, ".config")
	path := filepath.Join(config, "recent-app")
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "data"), []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	candidates, err := scanConfigCleaner(home, DistroUnknown)
	if err != nil {
		t.Fatal(err)
	}
	for _, candidate := range candidates {
		if candidate.Path == path {
			t.Fatalf("recent config should be ignored: %s", path)
		}
	}
}

func TestSafeCleanRemovalKeepsDeletionInsideHome(t *testing.T) {
	home := t.TempDir()
	inside := filepath.Join(home, ".config", "app")
	outside := filepath.Join(filepath.Dir(home), "other")
	if err := os.MkdirAll(inside, 0755); err != nil {
		t.Fatal(err)
	}

	if !safeCleanRemoval(home, inside) {
		t.Fatalf("path inside home should be allowed: %s", inside)
	}
	if safeCleanRemoval(home, outside) {
		t.Fatalf("path outside home should be rejected: %s", outside)
	}
	if safeCleanRemoval(home, home) {
		t.Fatal("home root itself should not be removable")
	}
}

func TestFormatCleanAge(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	old := now.Add(-181 * 24 * time.Hour)
	if got := formatCleanAge(old, now); got != "181 días" {
		t.Fatalf("formatCleanAge() = %q, want 181 días", got)
	}
}

func TestScanConfigCleanerFindsOldFileInUserFolder(t *testing.T) {
	home := t.TempDir()
	folder := filepath.Join(home, "Documentos")
	if err := os.MkdirAll(folder, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(folder, "archivo-antiguo.txt")
	if err := os.WriteFile(path, []byte("contenido antiguo"), 0644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-365 * 24 * time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}

	candidates, err := scanConfigCleaner(home, DistroUnknown)
	if err != nil {
		t.Fatal(err)
	}
	for _, candidate := range candidates {
		if candidate.Path == path {
			if candidate.Category != "files" {
				t.Fatalf("old file category = %q, want files", candidate.Category)
			}
			return
		}
	}
	t.Fatalf("old user file was not found: %s", path)
}

func TestScanConfigCleanerHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := scanConfigCleanerWithContext(ctx, t.TempDir(), DistroUnknown, nil)
	if err != context.Canceled {
		t.Fatalf("canceled scan error = %v, want context.Canceled", err)
	}
}

func TestScanCleanCandidateExcludesInstalledApp(t *testing.T) {
	dir := t.TempDir()
	appDir := filepath.Join(dir, "firefox")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "profile"), []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-365 * 24 * time.Hour)
	if err := os.Chtimes(appDir, old, old); err != nil {
		t.Fatal(err)
	}
	native := map[string]bool{"firefox": true}
	if _, ok := scanCleanCandidate(appDir, ".config", "native", time.Now(), native, map[string]bool{}); ok {
		t.Fatal("installed application candidate should be excluded")
	}
}

func TestScanOldUserFoldersListsFoldersOnly(t *testing.T) {
	home := t.TempDir()
	documents := filepath.Join(home, "Documentos")
	if err := os.MkdirAll(documents, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(documents, "old.txt"), []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-365 * 24 * time.Hour)
	if err := os.Chtimes(documents, old, old); err != nil {
		t.Fatal(err)
	}

	candidates, err := scanOldUserFolders(context.Background(), home, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, candidate := range candidates {
		if candidate.Path == documents {
			if candidate.Category != "files" {
				t.Fatalf("folder category = %q, want files", candidate.Category)
			}
			return
		}
	}
	t.Fatalf("old user folder was not listed: %s", documents)
}

func TestRemoveOldFilesKeepsSelectedFolder(t *testing.T) {
	root := t.TempDir()
	oldFile := filepath.Join(root, "old.txt")
	recentFile := filepath.Join(root, "recent.txt")
	if err := os.WriteFile(oldFile, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(recentFile, []byte("recent"), 0644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-365 * 24 * time.Hour)
	if err := os.Chtimes(oldFile, old, old); err != nil {
		t.Fatal(err)
	}

	removed, err := removeOldFilesUnderFolder(root, time.Now().Add(-180*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if removed == 0 {
		t.Fatal("old file should be counted as removed")
	}
	if _, err := os.Stat(root); err != nil {
		t.Fatalf("selected folder should remain: %v", err)
	}
	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Fatalf("old file should be removed: %v", err)
	}
	if _, err := os.Stat(recentFile); err != nil {
		t.Fatalf("recent file should remain: %v", err)
	}
}

func TestListVisibleUserFoldersExcludesHiddenFolders(t *testing.T) {
	home := t.TempDir()
	visible := filepath.Join(home, "Documentos")
	hidden := filepath.Join(home, ".config")
	if err := os.MkdirAll(visible, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(hidden, 0755); err != nil {
		t.Fatal(err)
	}

	folders, err := listVisibleUserFolders(home)
	if err != nil {
		t.Fatal(err)
	}
	for _, folder := range folders {
		if folder.Path == hidden {
			t.Fatal("hidden folder should be excluded")
		}
	}
	foundVisible := false
	for _, folder := range folders {
		if folder.Path == visible {
			foundVisible = true
			break
		}
	}
	if !foundVisible {
		t.Fatal("visible folder should be listed")
	}
}

func TestScanOldFilesInFolder(t *testing.T) {
	folder := t.TempDir()
	oldFile := filepath.Join(folder, "old.txt")
	recentFile := filepath.Join(folder, "recent.txt")
	if err := os.WriteFile(oldFile, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(recentFile, []byte("recent"), 0644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-365 * 24 * time.Hour)
	if err := os.Chtimes(oldFile, old, old); err != nil {
		t.Fatal(err)
	}

	files, err := scanOldFilesInFolder(context.Background(), folder)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if file.Path == oldFile {
			return
		}
		if file.Path == recentFile {
			t.Fatal("recent file should not be listed")
		}
	}
	t.Fatal("old file should be listed")
}

func TestIsPseudoMountExcludesSystemMounts(t *testing.T) {
	if !isPseudoMount("proc", "/proc") {
		t.Fatal("/proc should be treated as a pseudo mount")
	}
	if !isPseudoMount("btrfs", "/boot") {
		t.Fatal("/boot should be excluded")
	}
	if isPseudoMount("ext4", "/media/DATOS") {
		t.Fatal("/media/DATOS should be selectable")
	}
}

func TestSafeCleanRemovalWithinMountedRoots(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "old.txt")
	outside := filepath.Join(filepath.Dir(root), "outside.txt")
	if err := os.WriteFile(inside, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if !safeCleanRemovalWithinRoots([]string{root}, inside) {
		t.Fatal("file inside selected mounted root should be allowed")
	}
	if safeCleanRemovalWithinRoots([]string{root}, outside) {
		t.Fatal("file outside selected mounted root should be rejected")
	}
}
