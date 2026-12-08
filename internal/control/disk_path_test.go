package control

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	pb "github.com/nekopass/nekopass/internal/protocol"
)

func TestNormalizeDiskPath(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"/", "/"},
		{"  /  ", "/"},
		{"/var//lib/./nekopass-agent", "/var/lib/nekopass-agent"},
		{"/mnt/data/", "/mnt/data"},
	} {
		got, err := normalizeDiskPath(c.in)
		if err != nil || got != c.want {
			t.Fatalf("%q -> %q, %v", c.in, got, err)
		}
	}
	for _, in := range []string{"", "   ", "var/lib", "./data", "/bad\tpath", "/" + strings.Repeat("a", 600)} {
		if got, err := normalizeDiskPath(in); err == nil {
			t.Fatalf("accepted %q as %q", in, got)
		}
	}
}

// The admin UI round-trips whole node objects, so the 400 has to say which
// field broke strict decoding instead of "无效的请求内容".
func TestDecodeErrorNamesTheField(t *testing.T) {
	var input struct {
		Name string `json:"name"`
	}
	err := json.Unmarshal([]byte(`{"name":"x","probe":{"disk_ready":true}}`), &input)
	if err != nil {
		t.Fatal(err)
	}
	// json.Unmarshal is lenient; exercise the same strict decoder the handler uses.
	decoder := json.NewDecoder(strings.NewReader(`{"name":"x","probe":{"disk_ready":true}}`))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&input)
	if err == nil {
		t.Skip("decoder accepted unknown fields")
	}
	if message := decodeError(err); !strings.Contains(message, "probe") || !strings.Contains(message, "不支持字段") {
		t.Fatalf("unknown field not reported: %q", message)
	}
	decoder = json.NewDecoder(strings.NewReader(`{"name":5}`))
	err = decoder.Decode(&input)
	if message := decodeError(err); !strings.Contains(message, "name") || !strings.Contains(message, "类型") {
		t.Fatalf("type error not reported: %q", message)
	}
	if message := decodeError(errors.New("boom")); message != "无效的请求内容" {
		t.Fatalf("unexpected fallback: %q", message)
	}
}

// Stored probe JSON must keep zero-valued and negative signals; an idle disk
// legitimately reads 0 B/s and disk_ready=false is how the UI explains it.
func TestProbeSampleKeepsZeroAndFailureFields(t *testing.T) {
	data, err := json.Marshal(probeSample(&pb.Probe{DiskReady: false, DiskIoReady: true, DiskError: "statfs /var/lib/nekopass: no such file or directory"}))
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err = json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"disk_ready", "disk_io_ready", "disk_read_bytes_per_second", "disk_write_bytes_per_second", "disk_error", "cpu_ready", "memory_ready", "network_ready"} {
		if _, ok := decoded[key]; !ok {
			t.Fatalf("stored probe dropped %s: %s", key, data)
		}
	}
	if decoded["disk_read_bytes_per_second"] != float64(0) {
		t.Fatalf("zero rate not preserved: %v", decoded["disk_read_bytes_per_second"])
	}
	if decoded["disk_ready"] != false {
		t.Fatalf("disk_ready lost: %v", decoded["disk_ready"])
	}
	if decoded["disk_error"] != "statfs /var/lib/nekopass: no such file or directory" {
		t.Fatalf("disk_error lost: %v", decoded["disk_error"])
	}
}
