package repository

type Repository interface {
	Save(url string) error
	Get(url string) (string, error)
}
