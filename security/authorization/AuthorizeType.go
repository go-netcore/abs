package authorization

type AuthorizeType uint

const (
	AllowAnonymous AuthorizeType = 0
	Default        AuthorizeType = 1
	Policy         AuthorizeType = 2
	Roles          AuthorizeType = 3
)
