package cookie

import (
	"strings"
	"testing"
	"time"

	"github.com/go-netcore/core"
)

func TestBuilderBuildPreservesOptions(t *testing.T) {
	expiration := time.Date(2030, time.January, 2, 3, 4, 5, 0, time.UTC)
	builder := core.New[*Builder]()
	builder.Name().Set("session")
	builder.Value().Set("value")
	builder.Path().Set("/app")
	builder.Domain().Set("example.com")
	builder.HttpOnly().Set(false)
	builder.Secure().Set(true)
	builder.Expiration().Set(expiration)
	builder.SameSiteMode().Set(Strict)
	builder.SecurePolicy().Set(Always)
	builder.MaxAge().Set(120)
	builder.IsEssential().Set(true)
	builder._extensions = []string{"Partitioned"}

	options := builder.Build()
	if options.Path().Get() != "/app" || options.Domain().Get() != "example.com" {
		t.Fatalf("Build() lost path or domain: path=%q domain=%q", options.Path().Get(), options.Domain().Get())
	}
	if options.HttpOnly().Get() {
		t.Fatal("Build() forced HttpOnly instead of preserving the builder value")
	}
	if !options.Secure().Get() {
		t.Fatal("Build() lost Secure=true")
	}
	if options.SecurePolicy().Get() != Always {
		t.Fatalf("Build() SecurePolicy = %v, want Always", options.SecurePolicy().Get())
	}
	if !options.Expiration().Get().Equal(expiration) {
		t.Fatalf("Build() Expiration = %v, want %v", options.Expiration().Get(), expiration)
	}
	if options.SameSiteMode().Get() != Strict || options.MaxAge().Get() != 120 || !options.IsEssential().Get() {
		t.Fatal("Build() lost SameSite, MaxAge, or IsEssential")
	}
	if got := options.Extensions(); len(got) != 1 || got[0] != "Partitioned" {
		t.Fatalf("Build() Extensions = %v, want [Partitioned]", got)
	}

	options._extensions[0] = "Mutated"
	if builder._extensions[0] != "Partitioned" {
		t.Fatal("Build() extension slice aliases the builder")
	}
}

func TestBuilderToStringRejectsInvalidNames(t *testing.T) {
	invalidNames := []string{
		"",
		"bad name",
		"bad\r\nInjected",
		"bad;separator",
		"bad=value",
		"bad\\value",
		"中文",
		string([]byte{0x7f}),
	}
	for _, name := range invalidNames {
		builder := core.New[*Builder]()
		builder.Name().Set(name)
		builder.Value().Set("value")
		if got := builder.ToString(); got != "" {
			t.Errorf("ToString() accepted invalid name %q: %q", name, got)
		}
	}
}

func TestBuilderToStringWritesSecureAndFiltersValue(t *testing.T) {
	builder := core.New[*Builder]()
	builder.Name().Set("__Host-session")
	builder.Value().Set("a\r\nb")
	builder.Path().Set("/")
	builder.Secure().Set(true)
	builder.HttpOnly().Set(true)

	got := builder.ToString()
	if !strings.Contains(got, "; Secure") || !strings.Contains(got, "; HttpOnly") {
		t.Fatalf("ToString() = %q, want Secure and HttpOnly", got)
	}
	if strings.ContainsAny(got, "\r\n") {
		t.Fatalf("ToString() retained control characters: %q", got)
	}
}

func TestParseRejectsInvalidNames(t *testing.T) {
	store, cookies := Parse([]string{
		"bad\r\nInjected=value; good=ok",
		"中文=value",
		"=empty",
		"bad value=has space",
		"session=abc",
	})
	if _, ok := store["good"]; !ok {
		t.Fatal("Parse() rejected a valid cookie after an invalid one")
	}
	if _, ok := store["session"]; !ok {
		t.Fatal("Parse() rejected a valid cookie")
	}
	if len(cookies) != 2 {
		t.Fatalf("Parse() returned %d cookies, want 2", len(cookies))
	}
	for key := range store {
		if key == "bad\r\nInjected" || key == "中文" || key == "" {
			t.Fatalf("Parse() accepted invalid cookie name %q", key)
		}
	}
}
