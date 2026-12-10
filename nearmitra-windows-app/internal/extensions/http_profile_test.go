package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func httpProfileFixture(endpoint string) HTTPProfile {
	return HTTPProfile{SchemaVersion: 1, ID: "lab-temperature", Name: "Lab temperature", Unit: "degC", Endpoint: endpoint, ValuePath: []string{"sensor", "value"}, Simulated: true, Enabled: true}
}
func httpProfileJSON(t *testing.T, profile HTTPProfile) []byte {
	t.Helper()
	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
func httpProfileDefinition(t *testing.T, profile HTTPProfile) AdapterDefinition {
	t.Helper()
	definition, err := NewHTTPProfileAdapter(profile)
	if err != nil {
		t.Fatal("valid local profile rejected", err)
	}
	return definition
}
func httpProfileReadNumber(t *testing.T, definition AdapterDefinition, want float64) {
	t.Helper()
	value, err := definition.Provider.Read(context.Background())
	if err != nil || value.Number == nil || *value.Number != want || value.Job != nil {
		t.Fatal("typed reading missing or incorrect", value, err)
	}
}
func httpProfileReadFailure(t *testing.T, definition AdapterDefinition) {
	t.Helper()
	value, err := definition.Provider.Read(context.Background())
	if !errors.Is(err, ErrHTTPProfileRead) || value.Number != nil || value.Job != nil {
		t.Fatal("invalid reading exposed a value or nonstatic error", value, err)
	}
	if strings.Contains(err.Error(), "PRIVATE") || strings.Contains(err.Error(), "://") {
		t.Fatal("raw provider data entered the error")
	}
}

func TestHTTPProfileMetadataConstructionAndTypedZero(t *testing.T) {
	var requests, connections atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/reading" || r.URL.RawQuery != "" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("provider expanded its configured GET scope")
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"sensor":{"value":0},"unrelated":"PRIVATE_IGNORED"}`)
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	server.Start()
	defer server.Close()
	profile := httpProfileFixture(server.URL + "/reading")
	definition := httpProfileDefinition(t, profile)
	if requests.Load() != 0 || connections.Load() != 0 {
		t.Fatal("construction or declaration lookup contacted the sensor")
	}
	if ValidateManifest(definition.Manifest) != nil || len(definition.Manifest.Capabilities) != 1 {
		t.Fatal("profile did not produce a valid single-operation declaration")
	}
	capability := definition.Manifest.Capabilities[0]
	if capability.Access != "read" || capability.ValueType != "number" || capability.Unit != "degC" || !capability.Simulated || definition.Manifest.RequestedPermissions[0] != SensorReadPermission {
		t.Fatal("profile broadened access or lost explicit provenance")
	}
	httpProfileReadNumber(t, definition, 0)
	if requests.Load() != 1 || connections.Load() != 1 {
		t.Fatal("one explicit read did not make one configured request")
	}
}

func TestHTTPProfileValidationAndRequiredJSONFields(t *testing.T) {
	good := httpProfileFixture("http://127.0.0.1:43999/reading")
	for _, test := range []struct {
		name   string
		change func(*HTTPProfile)
	}{
		{"version", func(p *HTTPProfile) { p.SchemaVersion = 2 }}, {"empty id", func(p *HTTPProfile) { p.ID = "" }}, {"id traversal", func(p *HTTPProfile) { p.ID = "../private" }}, {"id uppercase", func(p *HTTPProfile) { p.ID = "UPPER" }}, {"id bound", func(p *HTTPProfile) { p.ID = strings.Repeat("a", 33) }},
		{"empty name", func(p *HTTPProfile) { p.Name = " " }}, {"name control", func(p *HTTPProfile) { p.Name = "Lab\nPRIVATE" }}, {"name bound", func(p *HTTPProfile) { p.Name = strings.Repeat("x", 129) }},
		{"unit missing", func(p *HTTPProfile) { p.Unit = "" }}, {"unit unicode", func(p *HTTPProfile) { p.Unit = "\u00b0C" }}, {"unit control", func(p *HTTPProfile) { p.Unit = "degC\nPRIVATE" }}, {"unit bound", func(p *HTTPProfile) { p.Unit = strings.Repeat("a", 33) }},
		{"path missing", func(p *HTTPProfile) { p.ValuePath = nil }}, {"path too deep", func(p *HTTPProfile) {
			p.ValuePath = make([]string, 9)
			for i := range p.ValuePath {
				p.ValuePath[i] = "value"
			}
		}}, {"path wildcard", func(p *HTTPProfile) { p.ValuePath = []string{"sensor", "*"} }}, {"path expression", func(p *HTTPProfile) { p.ValuePath = []string{"sensor.value()"} }}, {"path number", func(p *HTTPProfile) { p.ValuePath = []string{"0"} }}, {"path key bound", func(p *HTTPProfile) { p.ValuePath = []string{strings.Repeat("a", 65)} }},
		{"DNS", func(p *HTTPProfile) { p.Endpoint = "http://localhost:43999/reading" }}, {"public address", func(p *HTTPProfile) { p.Endpoint = "http://203.0.113.17:43999/reading" }}, {"wildcard", func(p *HTTPProfile) { p.Endpoint = "http://0.0.0.0:43999/reading" }}, {"IPv6", func(p *HTTPProfile) { p.Endpoint = "http://[::1]:43999/reading" }}, {"credentials", func(p *HTTPProfile) { p.Endpoint = "http://user:PRIVATE@127.0.0.1:43999/reading" }}, {"query", func(p *HTTPProfile) { p.Endpoint = "http://127.0.0.1:43999/reading?secret=PRIVATE" }}, {"fragment", func(p *HTTPProfile) { p.Endpoint = "http://127.0.0.1:43999/reading#PRIVATE" }}, {"file URL", func(p *HTTPProfile) { p.Endpoint = "file:///PRIVATE" }}, {"port zero", func(p *HTTPProfile) { p.Endpoint = "http://127.0.0.1:0/reading" }}, {"port overflow", func(p *HTTPProfile) { p.Endpoint = "http://127.0.0.1:65536/reading" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			profile := good
			profile.ValuePath = append([]string(nil), good.ValuePath...)
			test.change(&profile)
			definition, err := NewHTTPProfileAdapter(profile)
			if !errors.Is(err, ErrHTTPProfileInvalid) || definition.Provider != nil {
				t.Fatal("invalid profile produced an executable provider", err)
			}
			if strings.Contains(err.Error(), "PRIVATE") {
				t.Fatal("profile error leaked input")
			}
		})
	}
	valid := httpProfileJSON(t, good)
	for _, test := range []struct {
		name string
		data []byte
	}{
		{"malformed", []byte(`{`)}, {"unknown field", bytes.Replace(valid, []byte(`"id":`), []byte(`"command":"PRIVATE","id":`), 1)}, {"trailing", append(append([]byte(nil), valid...), []byte(` {}`)...)}, {"duplicate key", bytes.Replace(valid, []byte(`"schema_version":1`), []byte(`"schema_version":1,"schema_version":1`), 1)},
		{"case alias", bytes.Replace(valid, []byte(`"enabled":true`), []byte(`"Enabled":true`), 1)},
		{"case override", bytes.Replace(valid, []byte(`"enabled":true`), []byte(`"enabled":false,"Enabled":true`), 1)},
		{"escaped duplicate", bytes.Replace(valid, []byte(`"enabled":true`), []byte(`"enabled":false,"\u0065nabled":true`), 1)}, {"oversize", bytes.Repeat([]byte(" "), HTTPProfileLimit+1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ParseHTTPProfile(test.data); !errors.Is(err, ErrHTTPProfileInvalid) {
				t.Fatal("invalid profile JSON accepted", err)
			}
		})
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(valid, &fields); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"schema_version", "id", "name", "unit", "endpoint", "value_path", "simulated", "enabled"} {
		t.Run("missing "+name, func(t *testing.T) {
			copy := make(map[string]json.RawMessage, len(fields))
			for key, value := range fields {
				if key != name {
					copy[key] = value
				}
			}
			data, _ := json.Marshal(copy)
			if _, err := ParseHTTPProfile(data); !errors.Is(err, ErrHTTPProfileInvalid) {
				t.Fatal("missing required profile field accepted", name, err)
			}
		})
	}
}

func TestHTTPProfileDisabledAndCancelledBeforeReadMakeNoConnection(t *testing.T) {
	var requests, connections atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	server.Start()
	defer server.Close()
	profile := httpProfileFixture(server.URL + "/reading")
	profile.Enabled = false
	if definition, err := NewHTTPProfileAdapter(profile); !errors.Is(err, ErrHTTPProfileDisabled) || definition.Provider != nil {
		t.Fatal("disabled profile produced a provider", err)
	}
	profile.Enabled = true
	definition := httpProfileDefinition(t, profile)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	value, err := definition.Provider.Read(ctx)
	if !errors.Is(err, context.Canceled) || value.Number != nil || value.Job != nil || requests.Load() != 0 || connections.Load() != 0 {
		t.Fatal("disabled/cancelled work opened a connection or produced data", value, err)
	}
}

func TestHTTPProfileScopeIdentityIsStableAndConfigurationBound(t *testing.T) {
	good := httpProfileFixture("http://127.0.0.1:43999/reading")
	first, second := httpProfileDefinition(t, good), httpProfileDefinition(t, good)
	operation := first.Manifest.Capabilities[0].OperationID
	if operation != second.Manifest.Capabilities[0].OperationID || operation == ExternalTemperatureID || operation == LabJobReadID {
		t.Fatal("profile scope is unstable or inherits an existing operation")
	}
	for _, test := range []struct {
		name   string
		change func(*HTTPProfile)
	}{
		{"endpoint", func(p *HTTPProfile) { p.Endpoint = "http://127.0.0.1:43998/reading" }}, {"unit", func(p *HTTPProfile) { p.Unit = "percent" }}, {"mapping", func(p *HTTPProfile) { p.ValuePath = []string{"sensor", "other"} }}, {"provenance", func(p *HTTPProfile) { p.Simulated = false }},
	} {
		t.Run(test.name, func(t *testing.T) {
			changed := good
			test.change(&changed)
			next := httpProfileDefinition(t, changed)
			if next.Manifest.Capabilities[0].OperationID == operation {
				t.Fatal("configuration change reused an old permission scope")
			}
		})
	}
	if _, err := adapterManifest(operation); err == nil {
		t.Fatal("constructing a profile widened the default approved desktop catalog")
	}
	if !reflect.DeepEqual(SupportedAdapterManifests(), []Manifest{ExternalManifest(), LabJobManifest()}) {
		t.Fatal("profile construction changed existing default approval")
	}
}

func TestHTTPProfileImmutableMappingAndFailureCannotReusePriorNumber(t *testing.T) {
	var reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if reads.Add(1) == 1 {
			io.WriteString(w, `{"sensor":{"value":22.5,"other":99}}`)
		} else {
			io.WriteString(w, `{"sensor":{"other":99},"secret":"PRIVATE_BODY"}`)
		}
	}))
	defer server.Close()
	profile := httpProfileFixture(server.URL + "/reading")
	definition := httpProfileDefinition(t, profile)
	profile.ValuePath[1] = "other"
	profile.Unit = "percent"
	profile.Endpoint = "http://127.0.0.1:1/unused"
	httpProfileReadNumber(t, definition, 22.5)
	httpProfileReadFailure(t, definition)
	if reads.Load() != 2 || definition.Manifest.Capabilities[0].Unit != "degC" {
		t.Fatal("provider used mutated config or cached a failed read")
	}
}

func TestHTTPProfileRejectsInvalidReadingWithoutReturningPayload(t *testing.T) {
	deep := `0`
	for i := 0; i < 18; i++ {
		deep = `{"nested":` + deep + `}`
	}
	many := make([]string, 129)
	for i := range many {
		many[i] = fmt.Sprintf(`"field%d":0`, i)
	}
	for _, test := range []struct {
		name, body string
		status     int
	}{
		{"missing", `{"sensor":{}}`, 200}, {"null", `{"sensor":{"value":null}}`, 200}, {"string", `{"sensor":{"value":"22.5"}}`, 200}, {"boolean", `{"sensor":{"value":true}}`, 200}, {"array path", `{"sensor":[{"value":22.5}]}`, 200}, {"root array", `[{"sensor":{"value":22.5}}]`, 200}, {"nonfinite", `{"sensor":{"value":1e9999}}`, 200}, {"NaN", `{"sensor":{"value":NaN}}`, 200}, {"duplicate", `{"sensor":{"value":1,"value":2}}`, 200}, {"escaped duplicate", `{"sensor":{"value":1,"\u0076alue":2}}`, 200}, {"unrelated duplicate", `{"sensor":{"value":1},"x":1,"x":2}`, 200}, {"trailing", `{"sensor":{"value":1}} {}`, 200}, {"oversize", strings.Repeat(" ", HTTPReadingLimit+1), 200}, {"too deep", `{"sensor":{"value":1},"data":` + deep + `}`, 200}, {"too many members", `{"sensor":{"value":1},` + strings.Join(many, ",") + `}`, 200}, {"HTTP failure", "PRIVATE_BODY", 503},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.status)
				io.WriteString(w, test.body)
			}))
			defer server.Close()
			httpProfileReadFailure(t, httpProfileDefinition(t, httpProfileFixture(server.URL+"/reading")))
		})
	}
}

func TestHTTPProfileRedirectIsNotFollowedAndTLSIsNotBypassed(t *testing.T) {
	var outside atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		outside.Add(1)
		io.WriteString(w, `{"sensor":{"value":999}}`)
	}))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, http.StatusFound) }))
	defer redirect.Close()
	httpProfileReadFailure(t, httpProfileDefinition(t, httpProfileFixture(redirect.URL+"/reading")))
	if outside.Load() != 0 {
		t.Fatal("provider followed redirect outside its fixed endpoint")
	}
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		outside.Add(1)
		io.WriteString(w, `{"sensor":{"value":999}}`)
	}))
	defer secure.Close()
	httpProfileReadFailure(t, httpProfileDefinition(t, httpProfileFixture(secure.URL+"/reading")))
	if outside.Load() != 0 {
		t.Fatal("provider bypassed upstream certificate validation")
	}
}

func TestHTTPProfileCallerDeadlineBoundsHeadersAndBody(t *testing.T) {
	for _, body := range []bool{false, true} {
		t.Run(fmt.Sprintf("body=%t", body), func(t *testing.T) {
			entered := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if body {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(200)
					w.(http.Flusher).Flush()
				}
				close(entered)
				<-r.Context().Done()
			}))
			defer server.Close()
			definition := httpProfileDefinition(t, httpProfileFixture(server.URL+"/reading"))
			ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
			defer cancel()
			start := time.Now()
			value, err := definition.Provider.Read(ctx)
			if !errors.Is(err, context.DeadlineExceeded) || value.Number != nil || value.Job != nil || time.Since(start) > 2*time.Second {
				t.Fatal("caller deadline did not bound provider work", err)
			}
			select {
			case <-entered:
			default:
				t.Fatal("deadline test never reached its local fixture")
			}
		})
	}
}

func TestHTTPProfileOwnTimeoutBoundsAStalledBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	defer server.CloseClientConnections()
	definition := httpProfileDefinition(t, httpProfileFixture(server.URL+"/reading"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	start := time.Now()
	go func() {
		value, err := definition.Provider.Read(ctx)
		if value.Number != nil || value.Job != nil {
			done <- errors.New("timeout returned a value")
			return
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || (!errors.Is(err, ErrHTTPProfileRead) && !errors.Is(err, context.DeadlineExceeded)) || time.Since(start) < 150*time.Millisecond || time.Since(start) > 4500*time.Millisecond {
			t.Fatal("own provider timeout missing or leaked error", err)
		}
	case <-time.After(4500 * time.Millisecond):
		cancel()
		server.CloseClientConnections()
		t.Fatal("provider has no bounded own body timeout")
	}
}

func TestHTTPProfileLocalFileIsBoundedAndReadOnce(t *testing.T) {
	var reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reads.Add(1)
		io.WriteString(w, `{"sensor":{"value":18.75}}`)
	}))
	defer server.Close()
	profile := httpProfileFixture(server.URL + "/reading")
	file := filepath.Join(t.TempDir(), "profile.json")
	if err := os.WriteFile(file, httpProfileJSON(t, profile), 0600); err != nil {
		t.Fatal(err)
	}
	definition, err := NewHTTPProfileAdapterFile(file)
	if err != nil || reads.Load() != 0 {
		t.Fatal("file loading started sensor read", err)
	}
	if err := os.WriteFile(file, []byte("PRIVATE_INVALID_CONFIG"), 0600); err != nil {
		t.Fatal(err)
	}
	httpProfileReadNumber(t, definition, 18.75)
	if _, err := NewHTTPProfileAdapterFile(file); !errors.Is(err, ErrHTTPProfileInvalid) || strings.Contains(err.Error(), file) || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatal("invalid file produced provider or leaked path", err)
	}
	if err := os.WriteFile(file, bytes.Repeat([]byte(" "), HTTPProfileLimit+1), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewHTTPProfileAdapterFile(file); !errors.Is(err, ErrHTTPProfileInvalid) {
		t.Fatal("oversize profile file accepted", err)
	}
	if _, err := NewHTTPProfileAdapterFile(filepath.Join(t.TempDir(), "missing.json")); !errors.Is(err, ErrHTTPProfileInvalid) {
		t.Fatal("unreadable profile file accepted", err)
	}
}

func TestHTTPProfileExactByteLimitsPreserveOtherwiseValidJSON(t *testing.T) {
	profileJSON := httpProfileJSON(t, httpProfileFixture("http://127.0.0.1:43999/reading"))
	atProfileLimit := append(append([]byte(nil), profileJSON...), bytes.Repeat([]byte(" "), HTTPProfileLimit-len(profileJSON))...)
	if _, err := ParseHTTPProfile(atProfileLimit); err != nil {
		t.Fatal("valid profile at byte ceiling rejected", err)
	}
	if _, err := ParseHTTPProfile(append(atProfileLimit, ' ')); !errors.Is(err, ErrHTTPProfileInvalid) {
		t.Fatal("valid JSON above profile byte ceiling accepted", err)
	}
	base := []byte(`{"sensor":{"value":7}}`)
	body := append(base, bytes.Repeat([]byte(" "), HTTPReadingLimit-len(base))...)
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if count.Add(1) == 1 {
			w.Write(body)
		} else {
			w.Write(append(body, ' '))
		}
	}))
	defer server.Close()
	definition := httpProfileDefinition(t, httpProfileFixture(server.URL+"/reading"))
	httpProfileReadNumber(t, definition, 7)
	httpProfileReadFailure(t, definition)
	if count.Load() != 2 {
		t.Fatal("boundary test did not execute both explicit reads")
	}
}

func TestHTTPProfileBoundedUnselectedMetadataDoesNotChangeTypedReading(t *testing.T) {
	for _, test := range []struct {
		name  string
		items int
		valid bool
	}{{"within node budget", 508, true}, {"above node budget", 509, false}} {
		t.Run(test.name, func(t *testing.T) {
			body := `{"sensor":{"value":5},"metadata":[` + strings.TrimSuffix(strings.Repeat("0,", test.items), ",") + `]}`
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, body)
			}))
			defer server.Close()
			definition := httpProfileDefinition(t, httpProfileFixture(server.URL+"/reading"))
			if test.valid {
				httpProfileReadNumber(t, definition, 5)
			} else {
				httpProfileReadFailure(t, definition)
			}
		})
	}
}

func TestHTTPProfileRawInvalidUTF8CannotBeNormalizedIntoValidInput(t *testing.T) {
	valid := httpProfileJSON(t, httpProfileFixture("http://127.0.0.1:43999/reading"))
	invalidProfile := bytes.Replace(valid, []byte("Lab temperature"), []byte{0xff}, 1)
	if bytes.Equal(invalidProfile, valid) {
		t.Fatal("profile UTF8 fixture was not changed")
	}
	if _, err := ParseHTTPProfile(invalidProfile); !errors.Is(err, ErrHTTPProfileInvalid) {
		t.Fatal("invalid raw UTF8 profile name became valid replacement text", err)
	}
	invalidReading := append([]byte(`{"sensor":{"value":9},"unselected":"`), 0xff)
	invalidReading = append(invalidReading, []byte(`"}`)...)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(invalidReading)
	}))
	defer server.Close()
	httpProfileReadFailure(t, httpProfileDefinition(t, httpProfileFixture(server.URL+"/reading")))
}
