package auth

type Credentials interface {
}

type Validator interface {
	Validate(credentials Credentials) bool

	// IsPermitted reports whether the identity is still configured, so that a live session cannot outlive
	// the credential it was created from
	IsPermitted(username string) bool
}
