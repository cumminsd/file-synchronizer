package port

type SecretStore interface {
	Store(ref string, secret string) error
	Fetch(ref string) (string, error)
	Delete(ref string) error
}
