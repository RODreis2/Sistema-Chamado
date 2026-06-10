package repositories

import (
	"errors"

	"backend/internal/models"
)

var ErrChamadoNotFound = errors.New("chamado nao encontrado")

type ChamadoRepository interface {
	ListResponsibles() ([]models.Responsible, error)
	CreateResponsible(name string) (models.Responsible, error)
	ListChamados(filters models.ChamadoFilters) ([]models.Chamado, error)
	GetChamado(id int64) (models.Chamado, error)
	CreateChamado(chamado models.Chamado) (models.Chamado, error)
	UpdateChamado(id int64, chamado models.Chamado) (models.Chamado, error)
	DeleteChamado(id int64) error
	CountOpenChamadosByResponsible() (map[int64]int, error)
	Stats() (models.ChamadoStats, error)
}
