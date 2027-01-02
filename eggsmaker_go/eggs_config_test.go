package main

import (
	"encoding/json"
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestEggsConfigYAMLRoundTrip(t *testing.T) {
	config := defaultEggsConfig()
	config.Remaster.User = `custom "user"`
	config.Remaster.Password = `p@ss: "word"`
	config.Remaster.Compression.Algorithm = "xz"
	config.Remaster.Compression.Level = 6
	config.Remaster.ISOPrefix = "my-linux"
	config.Remaster.Installer = "krill"
	ramMode := false
	config.Remaster.RamMode = &ramMode

	data, err := yaml.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	var decoded eggsConfigData
	if err := yaml.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Remaster.User != config.Remaster.User ||
		decoded.Remaster.Password != config.Remaster.Password ||
		decoded.Remaster.Compression.Algorithm != config.Remaster.Compression.Algorithm ||
		decoded.Remaster.Compression.Level != config.Remaster.Compression.Level ||
		decoded.Remaster.ISOPrefix != config.Remaster.ISOPrefix ||
		decoded.Remaster.Installer != config.Remaster.Installer ||
		decoded.Remaster.RamMode == nil || *decoded.Remaster.RamMode {
		t.Fatalf("configuration YAML round trip changed values: %+v", decoded.Remaster)
	}
}

func TestEggsConfigTranslations(t *testing.T) {
	for _, lang := range []string{"en", "pt", "it"} {
		for _, source := range []string{"Configuración", "Guardar", "Cancelar", "Sí", "Usuario Live:", "Modo RAM:", "Exclusiones para la ISO"} {
			if _, ok := eggsConfigTranslations[lang][source]; !ok {
				t.Errorf("missing %s translation for %q", lang, source)
			}
		}
		if got := tr("pt", "No"); got != "Não" {
			t.Errorf("Portuguese No translation = %q", got)
		}
	}
}

func TestEggsModernSetArgs(t *testing.T) {
	config := defaultEggsConfig()
	config.Remaster.User = "live"
	config.Remaster.Password = "secret"
	config.Remaster.Compression.Algorithm = "zstd"
	config.Remaster.Compression.Level = 5
	config.Remaster.ISOPrefix = "my-live"
	config.Remaster.Installer = "calamares"

	got := eggsModernSetArgs(config)
	want := []string{
		"--set", "user=live",
		"--set", "password=secret",
		"--set", "compression=zstd",
		"--set", "level=5",
		"--set", "iso_prefix=my-live",
		"--set", "installer=calamares",
		"--set", "ram_mode=true",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("eggsModernSetArgs() = %#v, want %#v", got, want)
	}
}

func TestEggsModernConfigJSON(t *testing.T) {
	data := []byte(`{"user":"live","password":"secret","compression_algo":"xz","compression_level":7,"iso_prefix":"custom-prefix","installer":"krill","ram_mode":false}`)
	var modern eggsModernConfigJSON
	if err := json.Unmarshal(data, &modern); err != nil {
		t.Fatal(err)
	}
	if modern.User != "live" || modern.Password != "secret" ||
		modern.CompressionAlgo != "xz" || modern.CompressionLevel != 7 ||
		modern.ISOPrefix != "custom-prefix" || modern.Installer != "krill" ||
		modern.RamMode == nil || *modern.RamMode {
		t.Fatalf("unexpected modern JSON data: %+v", modern)
	}
}
