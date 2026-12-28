package config_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"archdoc.dev/internal/config"
)

// updateSchema republishes the schema outside internal/. Run
// `go test ./internal/config -update-schema` after changing it.
var updateSchema = flag.Bool("update-schema", false, "rewrite the published schema from the embedded copy")

const publishedSchema = "../../schema/config/v1.json"

func TestThePublishedSchemaMatchesTheEmbeddedOne(t *testing.T) {
	if *updateSchema {
		if err := os.MkdirAll(filepath.Dir(publishedSchema), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(publishedSchema, config.JSONSchema, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(publishedSchema)
	if err != nil {
		t.Fatalf("%s is missing: %v (run go test ./internal/config -update-schema)", publishedSchema, err)
	}
	if string(got) != string(config.JSONSchema) {
		t.Errorf("%s differs from the embedded schema; run go test ./internal/config -update-schema", publishedSchema)
	}

	var schema struct {
		ID string `json:"$id"`
	}
	if err := json.Unmarshal(config.JSONSchema, &schema); err != nil {
		t.Fatal(err)
	}
	if want := "https://archdoc.dev/schema/config/v1.json"; schema.ID != want {
		t.Errorf("$id = %q, want %q", schema.ID, want)
	}
}

func TestKeysListsSchemaFirst(t *testing.T) {
	want := config.Key{Name: "$schema", Type: "string"}
	if got := config.Keys[0]; !reflect.DeepEqual(got, want) {
		t.Errorf("the first key is %+v, want %+v", got, want)
	}
}

func TestLoadAcceptsAnyStringAsSchema(t *testing.T) {
	without, err := config.Load(writeConfig(t, `{"name":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	without.Path = ""

	for _, value := range []string{"https://archdoc.dev/schema/config/v1.json", "./schema/config/v1.json", "x", ""} {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		c, err := config.Load(writeConfig(t, `{"$schema":`+string(encoded)+`,"name":"x"}`))
		if err != nil {
			t.Errorf("$schema %q was refused: %v", value, err)
			continue
		}
		if c.Schema != value {
			t.Errorf("$schema %q loaded as %q", value, c.Schema)
		}
		// The key changes nothing else the file is read as.
		c.Schema, c.Path = "", ""
		if !reflect.DeepEqual(c, without) {
			t.Errorf("$schema %q loaded as %+v, want %+v", value, c, without)
		}
	}
}

func TestLoadRefusesASchemaThatIsNotAString(t *testing.T) {
	for _, value := range []string{`1`, `true`, `{}`, `["x"]`, `null`} {
		_, err := config.Load(writeConfig(t, `{"$schema":`+value+`,"name":"x"}`))
		if err == nil {
			t.Errorf("$schema %s was accepted", value)
			continue
		}
		if !strings.Contains(err.Error(), "$schema") {
			t.Errorf("$schema %s: the error does not name the key: %v", value, err)
		}
	}
}

func TestLoadRefusesSchemaInAnotherCase(t *testing.T) {
	_, err := config.Load(writeConfig(t, `{"name":"x","$Schema":"y"}`))
	if err == nil || !strings.Contains(err.Error(), `unknown key "$Schema"`) {
		t.Errorf("$Schema was not refused as an unknown key: %v", err)
	}
}

func TestSettingsInIgnoresASchemaKey(t *testing.T) {
	got, err := config.SettingsIn([]byte(`{"$schema":"y","name":"x","root":"docs","strict":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := (config.Settings{Root: "docs", Strict: false}); got != want {
		t.Errorf("SettingsIn = %+v, want %+v", got, want)
	}
}
