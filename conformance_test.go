package directives

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
)

type conformanceCase struct {
	ID, Template, Difference string
	RouteName                string `json:"route_name"`
	Data                     map[string]any
	Errors                   json.RawMessage
	Debug                    bool
	Strict                   bool
	Public                   struct {
		Manifest  json.RawMessage
		Manifests map[string]json.RawMessage
		Hot       *string
		Debug     bool   `json:"app_debug"`
		MixURL    string `json:"mix_url"`
		HotProxy  string `json:"mix_hot_proxy_url"`
	}
	Output, Error *string
	PHPError      string `json:"php_error"`
}

type fixture struct {
	ID, Error, Stdout string
	HTML              *string
	Exit              *int
}

func readCases[T any](t *testing.T, name string) []T {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var suite struct{ Cases []T }
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&suite); err != nil {
		t.Fatal(err)
	}
	return suite.Cases
}

func normalize(v any) any {
	switch v := v.(type) {
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return i
		}
		f, _ := v.Float64()
		return f
	case map[string]any:
		if v["$class"] == "stdClass" {
			return stdClass{}
		}
		for k, x := range v {
			v[k] = normalize(x)
		}
	case []any:
		for i, x := range v {
			v[i] = normalize(x)
		}
	}
	return v
}

type stdClass struct{}

func caseAssetFS(c conformanceCase) fstest.MapFS {
	files := fstest.MapFS{
		"js/app.js":       {Data: []byte("console.log(\"app\");\n")},
		"css/app.css":     {Data: []byte("body{color:red}\n")},
		"views/head.html": {Data: []byte("<meta charset=\"utf-8\">\n")},
		"readme.txt":      {Data: []byte("text\n")},
	}
	switch string(c.Public.Manifest) {
	case "":
		files["mix-manifest.json"] = &fstest.MapFile{Data: []byte(`{"/js/app.js":"/js/app.js?id=abc123","/css/app.css":"/css/app.css?id=def456"}`)}
	case "false":
	default:
		files["mix-manifest.json"] = &fstest.MapFile{Data: c.Public.Manifest}
	}
	if c.Public.Hot != nil {
		files["hot"] = &fstest.MapFile{Data: []byte(*c.Public.Hot + "\n")}
	}
	for directory, raw := range c.Public.Manifests {
		files[directory+"/mix-manifest.json"] = &fstest.MapFile{Data: raw}
	}
	return files
}

func loadFields(t *testing.T, raw json.RawMessage) []ErrorField {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if _, err := decoder.Token(); err != nil {
		t.Fatal(err)
	}
	var fields []ErrorField
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			t.Fatal(err)
		}
		var messages []string
		if err := decoder.Decode(&messages); err != nil {
			t.Fatal(err)
		}
		fields = append(fields, ErrorField{key.(string), messages})
	}
	return fields
}

func TestPHPConformance(t *testing.T) {
	count := 0
	for _, group := range []string{"conditions", "debug", "html", "instanceof", "routes", "stacks", "text"} {
		inputs := readCases[conformanceCase](t, "testdata/cases/"+group+".json")
		fixtures := readCases[fixture](t, "testdata/conformance/"+group+".json")
		byID := make(map[string]fixture)
		for _, fixture := range fixtures {
			byID[fixture.ID] = fixture
		}
		for _, c := range inputs {
			expected, ok := byID[c.ID]
			if !ok {
				t.Fatalf("%s/%s has no PHP fixture", group, c.ID)
			}
			delete(byID, c.ID)
			count++
			t.Run(c.ID, func(t *testing.T) { comparePHP(t, c, expected) })
		}
		if len(byID) > 0 {
			t.Fatalf("%s has uncovered PHP fixtures: %v", group, byID)
		}
	}
	if count != 225 {
		t.Fatalf("replayed %d PHP fixtures, want 225", count)
	}
}

func comparePHP(t *testing.T, c conformanceCase, php fixture) {
	data := normalize(c.Data).(map[string]any)
	data["upper"] = strings.ToUpper
	data["asset"] = func(path string) string { return "http://localhost" + path }
	if len(c.Errors) != 0 {
		data["errors"] = loadFields(t, c.Errors)
	}
	opts := Extensions(WithPublicFS(caseAssetFS(c)), WithDebug(c.Debug || c.Public.Debug),
		WithMixURL(c.Public.MixURL), WithMixHotProxyURL(c.Public.HotProxy))
	engine := goblade.NewEnvironment(opts...)
	actual, err := engine.RenderString(c.Template, data, goblade.WithContext(WithRoute(context.Background(), c.RouteName)), goblade.StrictMissingKeys(c.Strict))
	if c.Difference == "debug-directives" {
		if php.Exit == nil || php.Stdout == "" || (*php.Exit == 0) != (c.ID != "dd") {
			t.Fatalf("unexpected PHP debug outcome (exit %v, stdout %q)", php.Exit, php.Stdout)
		}
	}
	if c.PHPError != php.Error {
		t.Fatalf("PHP exception = %q, want %q", php.Error, c.PHPError)
	}
	if c.Error != nil {
		if err == nil || !strings.Contains(err.Error(), *c.Error) {
			t.Fatalf("got (%q, %v), want error containing %q", actual, err, *c.Error)
		}
		if php.Error == "" && c.Difference == "" {
			t.Fatal("document Go-only error")
		}
		return
	}
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	want := php.HTML
	if c.Output != nil {
		if c.Difference == "" {
			t.Fatal("document Go-specific output")
		}
		if php.Error == "" && php.HTML != nil && *php.HTML == *c.Output {
			t.Fatalf("unnecessary Go output override: matches PHP HTML %q", *php.HTML)
		}
		want = c.Output
	}
	if want == nil {
		t.Fatalf("PHP had no HTML (error %q, stdout %q, exit %v), provide a Go expectation", php.Error, php.Stdout, php.Exit)
	}
	if actual != *want {
		t.Fatalf("got  %q\nwant %q", actual, *want)
	}
}
