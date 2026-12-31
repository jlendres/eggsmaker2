package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestStreamCommandDisplaysOutputBeforeProcessFinishes(t *testing.T) {
	test.NewTempApp(t)
	console := widget.NewMultiLineEntry()
	state := &AppState{Log: &LogView{entry: console}}

	finished := make(chan error, 1)
	go func() {
		finished <- state.streamCommand(context.Background(), "test", exec.Command("sh", "-c", "printf partial; sleep 0.7; printf done"))
	}()

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if strings.Contains(console.Text, "partial") {
			if strings.Contains(console.Text, "Proceso finalizado") {
				t.Fatal("process finished before partial output was displayed")
			}
			if err := <-finished; err != nil {
				t.Fatalf("streamCommand() error = %v", err)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("partial output was not displayed while the process was running")
}

func TestLogViewAppendKeepsCursorAtEnd(t *testing.T) {
	test.NewTempApp(t)
	console := widget.NewMultiLineEntry()
	console.SetText("previous\n")
	logView := &LogView{entry: console}
	logView.moveCursorToEnd()
	console.CursorRow = 0
	console.CursorColumn = 0

	logView.Append("next\nlast")

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if console.Text == "previous\nnext\nlast" &&
			console.CursorRow == 2 && console.CursorColumn == 4 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("log append left cursor at (%d, %d), want (2, 4)", console.CursorRow, console.CursorColumn)
}

func TestResolveEggsCommandPrefersNewCommand(t *testing.T) {
	dir := t.TempDir()
	eggs := filepath.Join(dir, "eggs")
	script := "#!/bin/sh\nif [ \"$1\" = \"--help\" ]; then echo 'produce destroy'; fi\nif [ \"$1\" = \"produce\" ] || [ \"$1\" = \"destroy\" ]; then exit 0; fi\nexit 1\n"
	if err := os.WriteFile(eggs, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	if got := resolveEggsCommand(context.Background(), eggs, "produce", "remaster"); got != "produce" {
		t.Fatalf("resolveEggsCommand(produce/remaster) = %q, want produce", got)
	}
	if got := resolveEggsCommand(context.Background(), eggs, "destroy", "kill"); got != "destroy" {
		t.Fatalf("resolveEggsCommand(destroy/kill) = %q, want destroy", got)
	}
}

func TestEggsBuildArguments(t *testing.T) {
	if got := eggsBuildArguments("produce", false); !reflect.DeepEqual(got, []string{"produce", "-y"}) {
		t.Fatalf("produce arguments = %v, want [produce -y]", got)
	}
	if got := eggsBuildArguments("produce", true); !reflect.DeepEqual(got, []string{"produce", "-y", "--clone"}) {
		t.Fatalf("produce clone arguments = %v, want [produce -y --clone]", got)
	}
	if got := eggsBuildArguments("remaster", true); !reflect.DeepEqual(got, []string{"remaster", "--clone"}) {
		t.Fatalf("legacy arguments = %v, want [remaster --clone]", got)
	}
}

func TestFreshEggsCommand(t *testing.T) {
	command := freshEggsCommand()
	for _, want := range []string{
		"releases/latest",
		"curl -fL",
		"--retry-all-errors",
		"eggs-setup-",
		"chmod +x",
		"uname -m",
		"\"$tmpdir/$asset\" -y",
	} {
		if !strings.Contains(command, want) {
			t.Fatalf("freshEggsCommand() missing %q", want)
		}
	}
}

func TestResolveEggsCommandFallsBackToLegacyCommand(t *testing.T) {
	dir := t.TempDir()
	eggs := filepath.Join(dir, "eggs")
	script := "#!/bin/sh\nif [ \"$1\" = \"--help\" ]; then echo 'remaster kill'; fi\nexit 1\n"
	if err := os.WriteFile(eggs, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	if got := resolveEggsCommand(context.Background(), eggs, "produce", "remaster"); got != "remaster" {
		t.Fatalf("resolveEggsCommand(produce/remaster) = %q, want remaster", got)
	}
	if got := resolveEggsCommand(context.Background(), eggs, "destroy", "kill"); got != "kill" {
		t.Fatalf("resolveEggsCommand(destroy/kill) = %q, want kill", got)
	}
}
