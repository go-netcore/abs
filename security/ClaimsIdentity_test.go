package security

import (
	"testing"

	"github.com/go-netcore/abs/security/claimTypes"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

func TestClaimsIdentityNameUsesClaimValue(t *testing.T) {
	identity := core.New[*ClaimsIdentity](collection.AsEnumerable(core.New[*Claim]("name", "alice")), "JWT")
	if identity.Name() != "alice" {
		t.Fatalf("Name() = %q, want alice", identity.Name())
	}
	if !identity.IsAuthenticated() {
		t.Fatal("identity with authentication type is not authenticated")
	}
}

func TestClaimsIdentityNameClaimTypeOverride(t *testing.T) {
	identity := core.New[*ClaimsIdentity]("JWT", "preferred_username", "role")
	identity._claims = collection.AsEnumerable(
		core.New[*Claim]("name", "ignored"),
		core.New[*Claim]("preferred_username", "alice"),
	)
	if identity.Name() != "alice" {
		t.Fatalf("Name() = %q, want alice", identity.Name())
	}
}

func TestClaimsIdentityNameUsesCanonicalAndPreferredNameClaims(t *testing.T) {
	identity := core.New[*ClaimsIdentity](collection.AsEnumerable(core.New[*Claim](claimTypes.Name, "alice")), "JWT", claimTypes.Name, claimTypes.Role)
	if identity.Name() != "alice" {
		t.Fatalf("Name() = %q, want alice", identity.Name())
	}

	preferred := core.New[*ClaimsIdentity](collection.AsEnumerable(core.New[*Claim](claimTypes.PreferredUserName, "alice2")), "JWT", claimTypes.Name, claimTypes.Role)
	if preferred.Name() != "alice2" {
		t.Fatalf("Name() = %q, want alice2", preferred.Name())
	}
}

func TestClaimsIdentityAuthenticationTypeControlsAuthentication(t *testing.T) {
	identity := core.New[*ClaimsIdentity](collection.AsEnumerable(core.New[*Claim]("name", "alice")), "")
	if identity.Name() != "alice" {
		t.Fatalf("Name() = %q, want alice", identity.Name())
	}
	if identity.IsAuthenticated() {
		t.Fatal("identity without authentication type is authenticated")
	}
}

func TestClaimsPrincipalIsInRoleUsesRoleValue(t *testing.T) {
	identity := core.New[*ClaimsIdentity](collection.AsEnumerable(
		core.New[*Claim](claimTypes.Role, "admin"),
		core.New[*Claim]("role", "editor"),
	), "JWT")
	principal := core.New[*ClaimsPrincipal](identity)
	if !principal.IsInRole("admin") || !principal.IsInRole("editor") {
		t.Fatal("IsInRole() did not match role claim values")
	}
	if principal.IsInRole("admin-not") {
		t.Fatal("IsInRole() accepted an unknown role")
	}
}

func TestClaimsPrincipalIsInRoleUsesConfiguredRoleClaimType(t *testing.T) {
	identity := core.New[*ClaimsIdentity](collection.AsEnumerable(
		core.New[*Claim]("groups", "administrator"),
		core.New[*Claim](claimTypes.Role, "ignored"),
	), "JWT", claimTypes.Name, "groups")
	principal := core.New[*ClaimsPrincipal](identity)
	if !principal.IsInRole("administrator") {
		t.Fatal("IsInRole() did not use the configured role claim type")
	}
	if principal.IsInRole("ignored") {
		t.Fatal("IsInRole() accepted a claim outside the configured role claim type")
	}
}

func TestClaimsPrincipalWithoutIdentityReturnsEmptyClaims(t *testing.T) {
	principal := core.New[*ClaimsPrincipal]()

	if got := principal.Claims().Count(); got != 0 {
		t.Fatalf("Claims().Count() = %d, want 0", got)
	}
	if claim := principal.FindFirst(func(*Claim) bool { return true }); claim != nil {
		t.Fatalf("FindFirst() = %v, want nil", claim)
	}
	if got := principal.FindAll(func(*Claim) bool { return true }).Count(); got != 0 {
		t.Fatalf("FindAll().Count() = %d, want 0", got)
	}
	if principal.IsInRole("admin") {
		t.Fatal("IsInRole() reported a role for an identity-less principal")
	}
}

func TestClaimsIdentityZeroValueReturnsEmptyClaims(t *testing.T) {
	identity := &ClaimsIdentity{}
	if got := identity.Claims().Count(); got != 0 {
		t.Fatalf("Claims().Count() = %d, want 0", got)
	}
	if claim := identity.FindFirst(func(*Claim) bool { return true }); claim != nil {
		t.Fatalf("FindFirst() = %v, want nil", claim)
	}
	if got := identity.FindAll(func(*Claim) bool { return true }).Count(); got != 0 {
		t.Fatalf("FindAll().Count() = %d, want 0", got)
	}
}
