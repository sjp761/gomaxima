package auth

type AuthContextType struct {
	CodeVerifier  string
	CodeChallenge string
	Code          *string
	Scopes        []string
	AccessToken   *string
	TokenFormat   *string
	ExpiresIn     *int64
	PCSign        *PCSignType
}
