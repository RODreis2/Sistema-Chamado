package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"backend/internal/models"
)

type PostgresChamadoRepository struct {
	db *sql.DB
}

func NewPostgresChamadoRepository(db *sql.DB) *PostgresChamadoRepository {
	return &PostgresChamadoRepository{db: db}
}

func (r *PostgresChamadoRepository) ListResponsibles() ([]models.Responsible, error) {
	rows, err := r.db.Query(`
		SELECT id, name, active, created_at
		FROM responsibles
		WHERE active = TRUE
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var responsibles []models.Responsible
	for rows.Next() {
		var responsible models.Responsible
		if err := rows.Scan(&responsible.ID, &responsible.Name, &responsible.Active, &responsible.CreatedAt); err != nil {
			return nil, err
		}
		responsibles = append(responsibles, responsible)
	}

	return responsibles, rows.Err()
}

func (r *PostgresChamadoRepository) CreateResponsible(name string) (models.Responsible, error) {
	row := r.db.QueryRow(`
		INSERT INTO responsibles (name, active)
		VALUES ($1, TRUE)
		RETURNING id, name, active, created_at
	`, name)

	var responsible models.Responsible
	if err := row.Scan(&responsible.ID, &responsible.Name, &responsible.Active, &responsible.CreatedAt); err != nil {
		return models.Responsible{}, err
	}

	return responsible, nil
}

func (r *PostgresChamadoRepository) ListChamados(filters models.ChamadoFilters) ([]models.Chamado, error) {
	query := `
		SELECT id, title, description, priority, status, responsible_id, created_at, updated_at
		FROM tickets
	`
	conditions := make([]string, 0, 4)
	args := make([]any, 0, 4)

	if filters.Status != nil {
		args = append(args, string(*filters.Status))
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if filters.Priority != nil {
		args = append(args, string(*filters.Priority))
		conditions = append(conditions, fmt.Sprintf("priority = $%d", len(args)))
	}
	if filters.ResponsibleID != nil {
		args = append(args, *filters.ResponsibleID)
		conditions = append(conditions, fmt.Sprintf("responsible_id = $%d", len(args)))
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		args = append(args, "%"+strings.ToLower(search)+"%")
		conditions = append(conditions, fmt.Sprintf("(LOWER(title) LIKE $%d OR LOWER(description) LIKE $%d)", len(args), len(args)))
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY updated_at DESC, id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chamados []models.Chamado
	for rows.Next() {
		chamado, err := scanChamado(rows)
		if err != nil {
			return nil, err
		}
		chamados = append(chamados, chamado)
	}

	return chamados, rows.Err()
}

func (r *PostgresChamadoRepository) GetChamado(id int64) (models.Chamado, error) {
	row := r.db.QueryRow(`
		SELECT id, title, description, priority, status, responsible_id, created_at, updated_at
		FROM tickets
		WHERE id = $1
	`, id)

	chamado, err := scanChamado(row)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Chamado{}, ErrChamadoNotFound
	}
	if err != nil {
		return models.Chamado{}, err
	}

	return chamado, nil
}

func (r *PostgresChamadoRepository) CreateChamado(chamado models.Chamado) (models.Chamado, error) {
	row := r.db.QueryRow(`
		INSERT INTO tickets (title, description, priority, status, responsible_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, title, description, priority, status, responsible_id, created_at, updated_at
	`, chamado.Title, chamado.Description, chamado.Priority, chamado.Status, chamado.ResponsibleID)

	return scanChamado(row)
}

func (r *PostgresChamadoRepository) UpdateChamado(id int64, chamado models.Chamado) (models.Chamado, error) {
	row := r.db.QueryRow(`
		UPDATE tickets
		SET title = $1,
		    description = $2,
		    priority = $3,
		    status = $4,
		    responsible_id = $5,
		    updated_at = NOW()
		WHERE id = $6
		RETURNING id, title, description, priority, status, responsible_id, created_at, updated_at
	`, chamado.Title, chamado.Description, chamado.Priority, chamado.Status, chamado.ResponsibleID, id)

	updated, err := scanChamado(row)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Chamado{}, ErrChamadoNotFound
	}
	if err != nil {
		return models.Chamado{}, err
	}

	return updated, nil
}

func (r *PostgresChamadoRepository) DeleteChamado(id int64) error {
	result, err := r.db.Exec("DELETE FROM tickets WHERE id = $1", id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrChamadoNotFound
	}

	return nil
}

func (r *PostgresChamadoRepository) CountOpenChamadosByResponsible() (map[int64]int, error) {
	rows, err := r.db.Query(`
		SELECT r.id, COUNT(t.id)
		FROM responsibles r
		LEFT JOIN tickets t
		  ON t.responsible_id = r.id
		 AND t.status IN ('open', 'in_progress')
		WHERE r.active = TRUE
		GROUP BY r.id
		ORDER BY r.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[int64]int)
	for rows.Next() {
		var responsibleID int64
		var count int
		if err := rows.Scan(&responsibleID, &count); err != nil {
			return nil, err
		}
		counts[responsibleID] = count
	}

	return counts, rows.Err()
}

func (r *PostgresChamadoRepository) Stats() (models.ChamadoStats, error) {
	row := r.db.QueryRow(`
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE status = 'open'),
			COUNT(*) FILTER (WHERE status = 'in_progress'),
			COUNT(*) FILTER (WHERE status = 'resolved'),
			COUNT(*) FILTER (WHERE priority = 'high')
		FROM tickets
	`)

	var stats models.ChamadoStats
	if err := row.Scan(&stats.Total, &stats.Open, &stats.InProgress, &stats.Resolved, &stats.HighPriority); err != nil {
		return models.ChamadoStats{}, err
	}

	return stats, nil
}

type chamadoScanner interface {
	Scan(dest ...any) error
}

func scanChamado(scanner chamadoScanner) (models.Chamado, error) {
	var chamado models.Chamado
	err := scanner.Scan(
		&chamado.ID,
		&chamado.Title,
		&chamado.Description,
		&chamado.Priority,
		&chamado.Status,
		&chamado.ResponsibleID,
		&chamado.CreatedAt,
		&chamado.UpdatedAt,
	)
	if err != nil {
		return models.Chamado{}, err
	}

	return chamado, nil
}
