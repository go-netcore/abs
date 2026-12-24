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
	if !options.HasSameSiteMode() {
		t.Fatal("Build() lost the explicit SameSiteMode marker")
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
		if got := builder.ToString(false); got != "" {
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

	got := builder.ToString(false)
	if !strings.Contains(got, "; Secure") || !strings.Contains(got, "; HttpOnly") {
		t.Fatalf("ToString() = %q, want Secure and HttpOnly", got)
	}
	if strings.ContainsAny(got, "\r\n") {
		t.Fatalf("ToString() retained control characters: %q", got)
	}
}

func TestBuilderToStringOmitsDefaultSameSite(t *testing.T) {
	builder := core.New[*Builder]()
	builder.Name().Set("plain")
	builder.Value().Set("value")

	if got := builder.ToString(false); got != "plain=value" {
		t.Fatalf("ToString(false) = %q, want plain=value", got)
	}
	if got := builder.ToString(true); got != "plain=value; Secure" {
		t.Fatalf("ToString(true) = %q, want plain=value; Secure", got)
	}
	if builder.HasSameSiteMode() {
		t.Fatal("zero-value builder reported an explicit SameSiteMode")
	}
}

func TestBuilderToStringSameSiteAndSecurePolicy(t *testing.T) {
	tests := []struct {
		name       string
		sameSite   SameSiteMode
		policy     SecurePolicy
		isHttps    bool
		wantSecure bool
		wantSite   string
	}{
		{name: "none forces secure on http", sameSite: None, policy: NonePolicy, isHttps: false, wantSecure: true, wantSite: "; SameSite=None"},
		{name: "lax none policy on https", sameSite: Lax, policy: NonePolicy, isHttps: true, wantSecure: false, wantSite: "; SameSite=Lax"},
		{name: "strict always policy", sameSite: Strict, policy: Always, isHttps: false, wantSecure: true, wantSite: "; SameSite=Strict"},
		{name: "lax same as request http", sameSite: Lax, policy: SameAsRequest, isHttps: false, wantSecure: false, wantSite: "; SameSite=Lax"},
		{name: "lax same as request https", sameSite: Lax, policy: SameAsRequest, isHttps: true, wantSecure: true, wantSite: "; SameSite=Lax"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := core.New[*Builder]()
			builder.Name().Set("session")
			builder.Value().Set("value")
			builder.SameSiteMode().Set(tt.sameSite)
			builder.SecurePolicy().Set(tt.policy)

			got := builder.ToString(tt.isHttps)
			actualSecure := strings.Contains(got, "; Secure")
			if actualSecure != tt.wantSecure {
				t.Fatalf("ToString(%v) = %q, Secure = %v, want %v", tt.isHttps, got, actualSecure, tt.wantSecure)
			}
			if !strings.Contains(got, tt.wantSite) {
				t.Fatalf("ToString(%v) = %q, want %q", tt.isHttps, got, tt.wantSite)
			}
		})
	}
}

func TestSecurePropertyMapsToSecurePolicy(t *testing.T) {
	options := core.New[*Options]()
	options.Secure().Set(true)
	if !options.Secure().Get() || options.SecurePolicy().Get() != Always {
		t.Fatalf("Secure(true) mapped to secure=%v policy=%v, want true/Always", options.Secure().Get(), options.SecurePolicy().Get())
	}

	options.Secure().Set(false)
	if options.Secure().Get() || options.SecurePolicy().Get() != NonePolicy {
		t.Fatalf("Secure(false) mapped to secure=%v policy=%v, want false/NonePolicy", options.Secure().Get(), options.SecurePolicy().Get())
	}

	options.SecurePolicy().Set(SameAsRequest)
	if options.Secure().Get() {
		t.Fatal("Secure() reported true for SameAsRequest")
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
