package bioskop

import "errors"

type Bioskop struct {
	ID     int     `json:"id"`
	Nama   string  `json:"nama"`
	Lokasi string  `json:"lokasi"`
	Rating float32 `json:"rating"`
}

type BioskopRequest struct {
	Nama   string `json:"nama"`
	Lokasi string `json:"lokasi"`
}

func (r *BioskopRequest) ValidateCreate() (err error) {
	if r.Nama == "" {
		return errors.New("nama required")
	}

	if r.Lokasi == "" {
		return errors.New("lokasi required")
	}

	return
}
