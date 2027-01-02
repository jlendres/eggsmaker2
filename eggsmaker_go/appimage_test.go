package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverAppImages(t *testing.T) {
	home := t.TempDir()
	appDir := filepath.Join(home, "Applications")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		t.Fatal(err)
	}
	appImage := filepath.Join(appDir, "Example.AppImage")
	if err := os.WriteFile(appImage, []byte("appimage"), 0755); err != nil {
		t.Fatal(err)
	}

	items, err := discoverAppImages(home)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range items {
		if item.Path == appImage {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("AppImage was not discovered: %s", appImage)
	}
}

func TestAppImageListRoundTrip(t *testing.T) {
	dir := t.TempDir()
	listPath := filepath.Join(dir, "lista-appimage.txt")
	items := []appImageItem{
		{Path: filepath.Join(dir, "A.AppImage"), Size: 100},
		{Path: filepath.Join(dir, "B.appimage"), Size: 200},
	}
	if err := writeAppImageList(listPath, items); err != nil {
		t.Fatal(err)
	}
	got, err := readAppImageList(listPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != items[0].Path || got[1] != items[1].Path {
		t.Fatalf("AppImage list = %#v, want %#v", got, items)
	}
}

func TestSafeAppImageRemoval(t *testing.T) {
	home := t.TempDir()
	appImage := filepath.Join(home, "Applications", "Test.AppImage")
	if err := os.MkdirAll(filepath.Dir(appImage), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(appImage, []byte("test"), 0755); err != nil {
		t.Fatal(err)
	}
	if !safeAppImageRemoval(home, appImage) {
		t.Fatal("AppImage inside home should be removable")
	}
	outside := filepath.Join(filepath.Dir(home), "Other.AppImage")
	if safeAppImageRemoval(home, outside) {
		t.Fatal("AppImage outside home should be rejected")
	}
}

func TestRemoveAppImageDesktopIntegration(t *testing.T) {
	home := t.TempDir()
	appImage := filepath.Join(home, "Applications", "Test.AppImage")
	applications := filepath.Join(home, ".local", "share", "applications")
	if err := os.MkdirAll(applications, 0755); err != nil {
		t.Fatal(err)
	}
	desktop := filepath.Join(applications, "test.desktop")
	if err := os.WriteFile(desktop, []byte("[Desktop Entry]\nExec="+appImage+" %U\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := removeAppImageDesktopIntegrations(home, appImage); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(desktop); !os.IsNotExist(err) {
		t.Fatalf("desktop integration should be removed: %v", err)
	}
}
