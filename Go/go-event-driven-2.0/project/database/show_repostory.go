package database

import (
	"context"
	"tickets/entities"

	"github.com/jmoiron/sqlx"
)

type ShowRepo struct {
	db *sqlx.DB
}

func NewShowRepository(db *sqlx.DB) *ShowRepo {
	return &ShowRepo{
		db: db,
	}
}

func (tr *ShowRepo) Create(show entities.Show) error {
	query := `
		INSERT INTO shows (show_id, dead_nation_id, number_of_tickets, start_time, title ,venue)
		VALUES (:show_id, :dead_nation_id, :number_of_tickets, :start_time, :title, :venue)
		ON CONFLICT (show_id) DO NOTHING
	`

	_, err := tr.db.NamedExec(query, map[string]interface{}{
		"show_id":           show.ShowID,
		"dead_nation_id":    show.DeadNationID,
		"number_of_tickets": show.NumberOfTickets,
		"start_time":        show.StartTime,
		"title":             show.Title,
		"venue":             show.Venue,
	})

	return err
}

func (tr *ShowRepo) Delete(ticketId string) error {
	query := `
		DELETE FROM tickets WHERE ticket_id = :ticket_id
	`

	_, err := tr.db.NamedExec(query, map[string]interface{}{
		"ticket_id": ticketId,
	})

	return err
}
func (s ShowRepo) ShowByID(ctx context.Context, showID string) (entities.Show, error) {
	var show entities.Show
	err := s.db.GetContext(ctx, &show, `SELECT * FROM shows WHERE show_id = $1`, showID)
	if err != nil {
		return entities.Show{}, err
	}

	return show, nil
}
func (tr *ShowRepo) Get(ctx context.Context) ([]entities.Ticket, error) {
	query := `SELECT * FROM tickets`

	var tickets []entities.Ticket
	err := tr.db.SelectContext(ctx, &tickets, query)
	if err != nil {
		return nil, err
	}

	return tickets, nil
}
