package domain

type App interface {
	Start() error
	Stop() error
}
