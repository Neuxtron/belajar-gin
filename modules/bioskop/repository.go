package bioskop

import "database/sql"

type Repository interface {
	CreateBioskop(bioskop BioskopRequest) (result Bioskop, err error)
}

type bioskopRepository struct {
	db *sql.DB
}

func NewRepository(database *sql.DB) Repository {
	return &bioskopRepository{
		db: database,
	}
}

func (r *bioskopRepository) CreateBioskop(bioskop BioskopRequest) (result Bioskop, err error) {
	sqlStmt := `
		INSERT INTO bioskop (nama, lokasi) VALUES
		($1, $2)
		Returning *
	`

	err = r.db.QueryRow(sqlStmt, bioskop.Nama, bioskop.Lokasi).
		Scan(&result.ID, &result.Nama, &result.Lokasi, &result.Rating)

	if err != nil {
		return
	}

	return
}
