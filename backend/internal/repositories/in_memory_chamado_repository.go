package repositories

import (
	"sort"
	"strings"
	"sync"
	"time"

	"backend/internal/models"
)

type InMemoryChamadoRepository struct {
	mu           sync.RWMutex
	nextID       int64
	chamados     map[int64]models.Chamado
	responsibles []models.Responsible
}

func NewInMemoryChamadoRepository() *InMemoryChamadoRepository {
	now := time.Now().UTC()

	return &InMemoryChamadoRepository{
		nextID:   1,
		chamados: make(map[int64]models.Chamado),
		responsibles: []models.Responsible{
			{ID: 1, Name: "Ana Souza", Active: true, CreatedAt: now},
			{ID: 2, Name: "Bruno Lima", Active: true, CreatedAt: now},
			{ID: 3, Name: "Carla Mendes", Active: true, CreatedAt: now},
		},
	}
}

func (r *InMemoryChamadoRepository) ListResponsibles() ([]models.Responsible, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	responsibles := make([]models.Responsible, 0, len(r.responsibles))
	for _, responsible := range r.responsibles {
		if responsible.Active {
			responsibles = append(responsibles, responsible)
		}
	}

	return responsibles, nil
}

func (r *InMemoryChamadoRepository) CreateResponsible(name string) (models.Responsible, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var nextID int64 = 1
	for _, responsible := range r.responsibles {
		if responsible.ID >= nextID {
			nextID = responsible.ID + 1
		}
	}

	responsible := models.Responsible{
		ID:        nextID,
		Name:      name,
		Active:    true,
		CreatedAt: time.Now().UTC(),
	}
	r.responsibles = append(r.responsibles, responsible)

	return responsible, nil
}

func (r *InMemoryChamadoRepository) ListChamados(filters models.ChamadoFilters) ([]models.Chamado, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	search := strings.ToLower(strings.TrimSpace(filters.Search))
	chamados := make([]models.Chamado, 0, len(r.chamados))

	for _, chamado := range r.chamados {
		if filters.Status != nil && chamado.Status != *filters.Status {
			continue
		}
		if filters.Priority != nil && chamado.Priority != *filters.Priority {
			continue
		}
		if filters.ResponsibleID != nil && chamado.ResponsibleID != *filters.ResponsibleID {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(chamado.Title), search) && !strings.Contains(strings.ToLower(chamado.Description), search) {
			continue
		}

		chamados = append(chamados, chamado)
	}

	sort.Slice(chamados, func(i, j int) bool {
		return chamados[i].UpdatedAt.After(chamados[j].UpdatedAt)
	})

	return chamados, nil
}

func (r *InMemoryChamadoRepository) GetChamado(id int64) (models.Chamado, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	chamado, ok := r.chamados[id]
	if !ok {
		return models.Chamado{}, ErrChamadoNotFound
	}

	return chamado, nil
}

func (r *InMemoryChamadoRepository) CreateChamado(chamado models.Chamado) (models.Chamado, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	chamado.ID = r.nextID
	chamado.CreatedAt = now
	chamado.UpdatedAt = now
	r.chamados[chamado.ID] = chamado
	r.nextID++

	return chamado, nil
}

func (r *InMemoryChamadoRepository) UpdateChamado(id int64, chamado models.Chamado) (models.Chamado, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	current, ok := r.chamados[id]
	if !ok {
		return models.Chamado{}, ErrChamadoNotFound
	}

	chamado.ID = id
	chamado.CreatedAt = current.CreatedAt
	chamado.UpdatedAt = time.Now().UTC()
	r.chamados[id] = chamado

	return chamado, nil
}

func (r *InMemoryChamadoRepository) DeleteChamado(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.chamados[id]; !ok {
		return ErrChamadoNotFound
	}

	delete(r.chamados, id)
	return nil
}

func (r *InMemoryChamadoRepository) CountOpenChamadosByResponsible() (map[int64]int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	counts := make(map[int64]int, len(r.responsibles))
	for _, responsible := range r.responsibles {
		if responsible.Active {
			counts[responsible.ID] = 0
		}
	}

	for _, chamado := range r.chamados {
		if chamado.Status.IsOpenForAssignment() {
			counts[chamado.ResponsibleID]++
		}
	}

	return counts, nil
}

func (r *InMemoryChamadoRepository) Stats() (models.ChamadoStats, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var stats models.ChamadoStats
	for _, chamado := range r.chamados {
		stats.Total++
		if chamado.Priority == models.PriorityHigh {
			stats.HighPriority++
		}

		switch chamado.Status {
		case models.StatusOpen:
			stats.Open++
		case models.StatusInProgress:
			stats.InProgress++
		case models.StatusResolved:
			stats.Resolved++
		}
	}

	return stats, nil
}
