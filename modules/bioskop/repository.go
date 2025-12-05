package bioskop

import "database/sql"

type Repository interface {
	AllBioskop() (result []Bioskop, err error)
	BioskopByID(id int) (result Bioskop, err error)
	CreateBioskop(bioskop BioskopRequest) (result Bioskop, err error)
	UpdateBioskop(bioskop Bioskop) (result Bioskop, err error)
	DeleteBioskop(id int) (err error)
}

type bioskopRepository struct {
	db *sql.DB
}

func NewRepository(database *sql.DB) Repository {
	return &bioskopRepository{
		db: database,
	}
}

func (r *bioskopRepository) AllBioskop() (result []Bioskop, err error) {
	sqlStmt := "SELECT * FROM bioskop"

	rows, err := r.db.Query(sqlStmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var bioskop Bioskop
		if err = rows.Scan(&bioskop.ID, &bioskop.Nama, &bioskop.Lokasi, &bioskop.Rating); err != nil {
			return nil, err
		}
		result = append(result, bioskop)
	}

	return
}

func (r *bioskopRepository) BioskopByID(id int) (result Bioskop, err error) {
	sqlStmt := "SELECT * FROM bioskop WHERE id=$1"

	err = r.db.QueryRow(sqlStmt, id).Scan(&result.ID, &result.Nama, &result.Lokasi, &result.Rating)
	if err != nil && err != sql.ErrNoRows {
		return result, err
	}

	return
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

func (r *bioskopRepository) UpdateBioskop(bioskop Bioskop) (result Bioskop, err error) {
	sql := `
			UPDATE bioskop SET nama=$1, lokasi=$2, rating=$3 WHERE id=$4
			Returning *
		`

	err = r.db.QueryRow(sql, bioskop.Nama, bioskop.Lokasi, bioskop.Rating, bioskop.ID).
		Scan(&result.ID, &result.Nama, &result.Lokasi, &result.Rating)

	return
}

func (r *bioskopRepository) DeleteBioskop(id int) (err error) {
	sql := "DELETE FROM bioskop WHERE id=$1"

	errs := r.db.QueryRow(sql, id)
	return errs.Err()
}
