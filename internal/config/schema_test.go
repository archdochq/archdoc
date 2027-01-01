package config_test

import (
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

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

// The dependency list is closed to a JSON Schema validator, in a test as in
// the binary (ADR-0005), so the schema is evaluated here by the keywords it
// uses. Nine can refuse a file, and violations applies them. annotations are
// the ones read and never applied. Any other keyword, and any of the nine in a
// form violations does not read, fails
// TestTheEvaluatorKnowsEveryKeywordTheSchemaUses, so violations applies every
// constraint the schema states. No test checks that a file in the lists below
// sits at the edge of each constraint, so a constraint added or tightened
// needs its file added to them.
var annotations = []string{"$schema", "$id", "title", "description", "default"}

func configSchema(t *testing.T) map[string]any {
	t.Helper()
	var schema map[string]any
	if err := json.Unmarshal(config.JSONSchema, &schema); err != nil {
		t.Fatal(err)
	}
	return schema
}

// jsonType names a decoded value as JSON Schema does. A number with no
// fractional part is an integer however it was written, so 180.0 and 1e2 are.
func jsonType(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case float64:
		if v == math.Trunc(v) {
			return "integer"
		}
		return "number"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return fmt.Sprintf("%T", value)
}

// violations is one message for each keyword of schema the value fails, and
// nothing where it passes.
func violations(schema map[string]any, value any) []string {
	// An integer is a number too.
	if want, ok := schema["type"].(string); ok && jsonType(value) != want && (want != "number" || jsonType(value) != "integer") {
		// Every other keyword applies to one type, so there is nothing more to say.
		return []string{fmt.Sprintf("is %s, want %s", jsonType(value), want)}
	}

	var out []string
	switch v := value.(type) {
	case string:
		if n, ok := schema["minLength"].(float64); ok && float64(utf8.RuneCountInString(v)) < n {
			out = append(out, fmt.Sprintf("is shorter than %v", n))
		}
	case float64:
		if n, ok := schema["minimum"].(float64); ok && v < n {
			out = append(out, fmt.Sprintf("is below %v", n))
		}
	case []any:
		if n, ok := schema["minItems"].(float64); ok && float64(len(v)) < n {
			out = append(out, fmt.Sprintf("holds fewer than %v items", n))
		}
		for i, item := range v {
			if unique, _ := schema["uniqueItems"].(bool); unique && slices.ContainsFunc(v[:i], func(earlier any) bool { return reflect.DeepEqual(earlier, item) }) {
				out = append(out, fmt.Sprintf("repeats item %d", i))
			}
			if items, ok := schema["items"].(map[string]any); ok {
				for _, m := range violations(items, item) {
					out = append(out, fmt.Sprintf("item %d %s", i, m))
				}
			}
		}
	case map[string]any:
		if required, ok := schema["required"].([]any); ok {
			for _, name := range required {
				if _, present := v[fmt.Sprint(name)]; !present {
					out = append(out, fmt.Sprintf("lacks %s", name))
				}
			}
		}
		properties, _ := schema["properties"].(map[string]any)
		for _, name := range slices.Sorted(maps.Keys(v)) {
			sub, declared := properties[name].(map[string]any)
			if !declared {
				switch additional := schema["additionalProperties"].(type) {
				case bool:
					if !additional {
						out = append(out, fmt.Sprintf("holds %s, which is not declared", name))
					}
					continue
				case map[string]any:
					sub = additional
				default:
					continue
				}
			}
			for _, m := range violations(sub, v[name]) {
				out = append(out, fmt.Sprintf("%s %s", name, m))
			}
		}
	}
	return out
}

func TestTheEvaluatorReadsAnIntegerAsANumber(t *testing.T) {
	if failed := violations(map[string]any{"type": "number"}, 3.0); len(failed) > 0 {
		t.Errorf("3 fails a schema typed number: %v", failed)
	}
	if failed := violations(map[string]any{"type": "integer"}, 1.5); len(failed) == 0 {
		t.Error("1.5 passes a schema typed integer")
	}
}

// unhandled is one message for each keyword of schema, or of a schema inside
// it, that violations would pass over: a keyword it does not know, or one it
// applies written in a form it does not read.
func unhandled(path string, schema map[string]any) []string {
	var out []string
	for _, keyword := range slices.Sorted(maps.Keys(schema)) {
		at, value, formed := path+"/"+keyword, schema[keyword], true
		switch keyword {
		case "type":
			_, formed = value.(string)
		case "minimum":
			_, formed = value.(float64)
		case "minLength", "minItems":
			// A length is a whole number that is not negative.
			n, ok := value.(float64)
			formed = ok && n >= 0 && n == math.Trunc(n)
		case "uniqueItems":
			_, formed = value.(bool)
		case "required":
			names, ok := value.([]any)
			formed = ok && !slices.ContainsFunc(names, func(name any) bool { _, isString := name.(string); return !isString })
		case "properties":
			// The names under properties are keys of archdoc.json, not
			// keywords: only their values are schemas.
			properties, ok := value.(map[string]any)
			formed = ok
			for _, name := range slices.Sorted(maps.Keys(properties)) {
				out = append(out, unhandledIn(at+"/"+name, properties[name])...)
			}
		case "items":
			out = append(out, unhandledIn(at, value)...)
		case "additionalProperties":
			if _, isBool := value.(bool); !isBool {
				out = append(out, unhandledIn(at, value)...)
			}
		default:
			if !slices.Contains(annotations, keyword) {
				out = append(out, fmt.Sprintf("%s is a keyword the evaluator in this file does not handle", at))
			}
		}
		if !formed {
			out = append(out, fmt.Sprintf("%s is written in a form the evaluator in this file does not read", at))
		}
	}
	return out
}

// unhandledIn is unhandled for a value that stands where a schema does. The
// evaluator reads a schema only where it is an object.
func unhandledIn(path string, value any) []string {
	schema, ok := value.(map[string]any)
	if !ok {
		return []string{fmt.Sprintf("%s is not an object, the one form of schema the evaluator in this file reads", path)}
	}
	return unhandled(path, schema)
}

func TestTheEvaluatorKnowsEveryKeywordTheSchemaUses(t *testing.T) {
	for _, message := range unhandled("#", configSchema(t)) {
		t.Error(message)
	}
}

func TestTheWalkFailsWhatTheEvaluatorPassesOver(t *testing.T) {
	for _, schema := range []string{
		`{"format":"uri"}`,
		`{"properties":{"a":{"format":"uri"}}}`,
		`{"items":{"pattern":"x"}}`,
		`{"additionalProperties":{"const":1}}`,
		`{"type":["array","null"]}`,
		`{"minLength":"1"}`,
		`{"minimum":"0"}`,
		`{"minItems":"1"}`,
		`{"minLength":0.5}`,
		`{"minLength":-1}`,
		`{"minItems":0.5}`,
		`{"minItems":-1}`,
		`{"uniqueItems":"true"}`,
		`{"required":"name"}`,
		`{"required":[1]}`,
		`{"properties":[]}`,
		`{"properties":{"a":true}}`,
		`{"items":false}`,
		`{"items":[{"type":"string"}]}`,
		`{"additionalProperties":"false"}`,
	} {
		var parsed map[string]any
		if err := json.Unmarshal([]byte(schema), &parsed); err != nil {
			t.Fatalf("%s is not JSON: %v", schema, err)
		}
		if len(unhandled("#", parsed)) == 0 {
			t.Errorf("the walk passes %s", schema)
		}
	}

	// A property may be named as a keyword is: only its value is a schema.
	named := map[string]any{"properties": map[string]any{"format": map[string]any{"type": "string"}}}
	if got := unhandled("#", named); len(got) > 0 {
		t.Errorf("the walk fails a property named format: %v", got)
	}
}

func TestTheSchemaDeclaresTheKeysTheTableGives(t *testing.T) {
	schema := configSchema(t)
	properties, _ := schema["properties"].(map[string]any)

	var names, required []string
	for _, key := range config.Keys {
		names = append(names, key.Name)
		if key.Required {
			required = append(required, key.Name)
		}
	}
	if declared := slices.Sorted(maps.Keys(properties)); !slices.Equal(declared, slices.Sorted(slices.Values(names))) {
		t.Errorf("the schema declares %v, and the table holds %v", declared, names)
	}
	var schemaRequired []string
	listed, _ := schema["required"].([]any)
	for _, name := range listed {
		schemaRequired = append(schemaRequired, fmt.Sprint(name))
	}
	if !slices.Equal(schemaRequired, required) {
		t.Errorf("the schema requires %v, and the table %v", schemaRequired, required)
	}

	for _, key := range config.Keys {
		property, ok := properties[key.Name].(map[string]any)
		if !ok {
			continue
		}
		if property["type"] != key.Type {
			t.Errorf("%s is %v in the schema and %s in the table", key.Name, property["type"], key.Type)
		}
		def, has := property["default"]
		if has != (key.Default != nil) {
			t.Errorf("%s: the schema gives a default (%t) where the table does not agree (%v)", key.Name, has, key.Default)
			continue
		}
		if !has {
			continue
		}
		// Through JSON, so each is compared as archdoc.json would spell it.
		inSchema, _ := json.Marshal(def)
		inTable, _ := json.Marshal(key.Default)
		if string(inSchema) != string(inTable) {
			t.Errorf("%s defaults to %s in the schema and %s in the table", key.Name, inSchema, inTable)
		}
		if failed := violations(property, def); len(failed) > 0 {
			t.Errorf("%s: its own default fails its schema: %v", key.Name, failed)
		}
	}
}

// initWrites is the file init writes where no flag is given: the same struct,
// holding the same constants, encoded the same way. A key added to the struct
// or a default changed reaches the accepted files without an edit here.
func initWrites() string {
	encoded, err := json.MarshalIndent(config.Config{
		Name:         "TheGamePanel",
		Branch:       config.DefaultBranch,
		Root:         config.DefaultRoot,
		Strict:       config.DefaultStrict,
		RefStaleDays: config.DefaultRefStaleDays,
	}, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

// accepted sit at the edge of each constraint the schema states. Each loads,
// and passes the schema.
var accepted = []string{
	initWrites(),
	`{"name":"x"}`,
	`{"name":"x","ref_stale_days":0}`,
	`{"name":"x","root":""}`,
	`{"name":"x","$schema":""}`,
	`{"name":"x","acknowledged":{}}`,
	`{"name":"x","acknowledged":{"adr/0003-storage-engine.md":["L07"]}}`,
	`{"name":"x","acknowledged":{"adr/0003-storage-engine.md":[""]}}`,
}

// refused break one constraint each. Each fails the schema, and is refused by
// Load. The test adds, for every key, a value of another type and null.
var refused = []string{
	`[]`,
	`{}`,
	`{"name":""}`,
	`{"name":"x","ref_stale_day":90}`,
	`{"name":"x","Branch":"main"}`,
	`{"name":"x","ref_stale_days":-1}`,
	`{"name":"x","acknowledged":{"a.md":"L07"}}`,
	`{"name":"x","acknowledged":{"a.md":[]}}`,
	`{"name":"x","acknowledged":{"a.md":["L07","L07"]}}`,
	`{"name":"x","acknowledged":{"a.md":[7]}}`,
	`{"name":"x","acknowledged":{"a.md":[null]}}`,
}

// refusedByLoadAlone pass the schema, which states less than Load checks.
var refusedByLoadAlone = []string{
	`{"name":"x","branch":"a..b"}`,
	`{"name":"x","root":"/abs"}`,
	`{"name":"x","root":".."}`,
	`{"name":"x","ref_stale_days":180.0}`,
	`{"name":"x","ref_stale_days":1e2}`,
	// Too large for the integer Load holds.
	`{"name":"x","ref_stale_days":99999999999999999999}`,
}

// judge reads one file both ways: whether Load accepts it, and what of the
// schema it fails.
func judge(t *testing.T, file string) (loadErr error, failed []string) {
	t.Helper()
	var parsed any
	if err := json.Unmarshal([]byte(file), &parsed); err != nil {
		t.Fatalf("%s is not JSON: %v", file, err)
	}
	_, loadErr = config.Load(writeConfig(t, file))
	return loadErr, violations(configSchema(t), parsed)
}

func TestEveryAcceptedFileLoadsAndPassesTheSchema(t *testing.T) {
	for _, file := range accepted {
		t.Run(file, func(t *testing.T) {
			loadErr, failed := judge(t, file)
			if loadErr != nil {
				t.Errorf("Load refused it: %v", loadErr)
			}
			if len(failed) > 0 {
				t.Errorf("the schema refused it: %v", failed)
			}
		})
	}
}

func TestEveryRefusedFileFailsLoadAndTheSchema(t *testing.T) {
	files := slices.Clone(refused)
	wrong := map[string]string{"string": `1`, "boolean": `"true"`, "integer": `"180"`, "object": `[]`}
	for _, key := range config.Keys {
		for _, value := range []string{wrong[key.Type], `null`} {
			if key.Name == "name" {
				files = append(files, `{"name":`+value+`}`)
				continue
			}
			files = append(files, `{"name":"x","`+key.Name+`":`+value+`}`)
		}
	}

	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			loadErr, failed := judge(t, file)
			if loadErr == nil {
				t.Error("Load accepted it")
			}
			if len(failed) == 0 {
				t.Error("the schema passed it")
			}
		})
	}
}

func TestTheSchemaPassesFilesLoadRefuses(t *testing.T) {
	for _, file := range refusedByLoadAlone {
		t.Run(file, func(t *testing.T) {
			loadErr, failed := judge(t, file)
			if loadErr == nil {
				t.Error("Load accepted it")
			}
			if len(failed) > 0 {
				t.Errorf("the schema refused it: %v", failed)
			}
		})
	}
}
