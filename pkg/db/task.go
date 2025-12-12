package db

import (
	"database/sql"
	"errors"
	"fmt"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(t *Task) (int64, error) {

	query := `INSERT INTO scheduler (date, title, comment, repeat) 
	        VALUES (?, ?, ?, ?)`

	res, err := Db.Exec(query, t.Date, t.Title, t.Comment, t.Repeat)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

func GetTask(id string) (*Task, error) {
	row := Db.QueryRow(
		`SELECT id, date, title, comment, repeat
		 FROM scheduler 
		 WHERE id = ?`,
		id,
	)

	var t Task

	err := row.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("task not found")
	}

	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return &t, nil
}

func UpdateTask(t *Task) error {
	res, err := Db.Exec(
		`UPDATE scheduler
		SET date = ?, title = ?, comment = ?, repeat = ?
		WHERE id = ?`,
		t.Date, t.Title, t.Comment, t.Repeat, t.ID,
	)
	if err != nil {
		return fmt.Errorf("update failed: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("no rows updated: id: %s", t.ID)
	}
	return nil
}

func DeleteTask(id string) error {
	res, err := Db.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if count == 0 {
		return fmt.Errorf("task with id %s not found", id)
	}

	return nil
}

func Tasks(limit int) ([]*Task, error) {
	rows, err := Db.Query(
		`SELECT id, date, title, comment, repeat 
		FROM scheduler LIMIT ?`,
		limit)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	var result []*Task

	for rows.Next() {
		var t Task
		err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
		if err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		result = append(result, &t)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("rows iteration error: %w", rows.Err())
	}
	if result == nil {
		result = []*Task{}
	}
	return result, nil
}
