package auth

import "crypto/subtle"

type UserCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type StaticUserPasswordValidator struct {
	permitted map[string]string
}

func NewStaticUserPasswordValidator(permitted map[string]string) Validator {
	return &StaticUserPasswordValidator{permitted: permitted}
}

func (v *StaticUserPasswordValidator) Validate(credentials Credentials) bool {
	userPwCredentials, ok := credentials.(*UserCredentials)

	if !ok || userPwCredentials == nil {
		return false
	}

	value, found := v.permitted[userPwCredentials.Username]
	if !found {
		return false
	}

	return subtle.ConstantTimeCompare([]byte(userPwCredentials.Password), []byte(value)) == 1
}

func (v *StaticUserPasswordValidator) IsPermitted(username string) bool {
	if username == "" {
		return false
	}

	_, found := v.permitted[username]

	return found
}
