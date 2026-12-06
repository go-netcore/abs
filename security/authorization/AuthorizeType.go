package authorization

// AuthorizeType identifies the authorization mode applied to a request.
type AuthorizeType uint

const (
	AllowAnonymous AuthorizeType = 0
	Default        AuthorizeType = 1
	Policy         AuthorizeType = 2
	Roles          AuthorizeType = 3
)
