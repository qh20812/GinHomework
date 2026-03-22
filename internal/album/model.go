package album

import (
	"fmt"
	"main/internal/db"
)

type album struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Artist  string  `json:"artist"`
	Price   float64 `json:"price"`
	OwnerID string  `json:"owner_id"`
}

type albumForPatch struct {
	ID     string   `json:"id"`
	Title  *string  `json:"title"`
	Artist *string  `json:"artist"`
	Price  *float64 `json:"price"`
}

func GetAll() ([]album, error) {
	if db.DB == nil {
		return nil, fmt.Errorf("db connection is not initialized")
	}

	rows, err := db.DB.Query(`SELECT id, title, artist, price, owner_id FROM albums`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]album, 0)
	for rows.Next() {
		var a album
		if err := rows.Scan(&a.ID, &a.Title, &a.Artist, &a.Price, &a.OwnerID); err != nil {
			return nil, err
		}
		result = append(result, a)
	}

	return result, nil
}

func GetOne(id string) (*album, error) {
	if db.DB == nil {
		return nil, fmt.Errorf("db connection is not initialized")
	}

	var a album
	query := `SELECT id, title, artist, price, owner_id FROM albums WHERE id = ? LIMIT 1`
	if err := db.DB.QueryRow(query, id).Scan(&a.ID, &a.Title, &a.Artist, &a.Price, &a.OwnerID); err != nil {
		return nil, err
	}
	return &a, nil
}

func CreateOne(a album) error {
	if db.DB == nil {
		return fmt.Errorf("db connection is not initialized")
	}

	query := `INSERT INTO albums (id, title, artist, price, owner_id) VALUES (?, ?, ?, ?, ?)`
	_, err := db.DB.Exec(query, a.ID, a.Title, a.Artist, a.Price, a.OwnerID)
	return err
}

func UpdatePatchOne(id string, update albumForPatch) (*album, error) {
	if db.DB == nil {
		return nil, fmt.Errorf("db connection is not initialized")
	}

	existing, err := GetOne(id)
	if err != nil {
		return nil, err
	}

	if update.Title != nil {
		existing.Title = *update.Title
	}
	if update.Artist != nil {
		existing.Artist = *update.Artist
	}
	if update.Price != nil {
		existing.Price = *update.Price
	}

	query := `UPDATE albums SET title = ?, artist = ?, price = ? WHERE id = ?`
	_, err = db.DB.Exec(query, existing.Title, existing.Artist, existing.Price, id)
	if err != nil {
		return nil, err
	}

	return existing, nil
}

func DeleteOne(id string) (bool, error) {
	if db.DB == nil {
		return false, fmt.Errorf("db connection is not initialized")
	}

	query := `DELETE FROM albums WHERE id = ?`
	result, err := db.DB.Exec(query, id)
	if err != nil {
		return false, err
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return deleted > 0, nil
}

