-- +migrate Up
-- +migrate StatementBegin

CREATE TABLE bioskop (
  id SERIAL PRIMARY KEY,
  nama varchar(255) NOT NULL,
  lokasi VARCHAR(255) NOT NULL,
  rating FLOAT NOT NULL DEFAULT 0
);

-- +migrate StatementEnd