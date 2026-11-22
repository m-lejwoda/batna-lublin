-- +goose Up
CREATE TABLE investment (
  id SERIAL PRIMARY KEY,
  name VARCHAR(255),
  office_location VARCHAR(255),
  phone VARCHAR(20),
  underground_parking_place BOOLEAN,
  surface_parking_place BOOLEAN,
  garage BOOLEAN,
  finish_date DATE NOT NULL
);

CREATE TABLE flat (
  id SERIAL PRIMARY KEY,
  flat_external_id VARCHAR(255) UNIQUE,
  floor_area INT,
  layout VARCHAR(512),
  floor_num INT,
  flat_number VARCHAR(20),
  building_number VARCHAR(20),
  rooms_number INT,
  balcony BOOLEAN,
  flat_link VARCHAR(512),
  investment_id INT NOT NULL,

  CONSTRAINT fk_flat_investment FOREIGN KEY (investment_id) REFERENCES investment(id)
);

CREATE TABLE parking_place (
  id SERIAL PRIMARY KEY,
  parking_place_external_id VARCHAR(255) UNIQUE,
  parking_type VARCHAR(20),
  floor_area INT,
  link VARCHAR(255),
  investment_id INT NOT NULL,

  CONSTRAINT fk_parking_place_investment FOREIGN KEY (investment_id) REFERENCES investment(id)
);

CREATE TABLE flat_status (
  id SERIAL PRIMARY KEY,
  price BIGINT,
  currency VARCHAR(10),
  status VARCHAR(20) CHECK (status IN ('free', 'reserved', 'sold')),
  flat_id INT NOT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,

  CONSTRAINT fk_flat_status_flat FOREIGN KEY (flat_id) REFERENCES flat(id)
);

CREATE TABLE parking_place_status (
  id SERIAL PRIMARY KEY,
  price BIGINT,
  currency VARCHAR(10),
  status VARCHAR(20) CHECK (status IN ('free', 'reserved', 'sold')),
  created_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,
  parking_place_id INT NOT NULL,

  CONSTRAINT fk_parking_place_status_parking_place FOREIGN KEY (parking_place_id) REFERENCES parking_place(id)
);

CREATE TABLE flat_comment (
  id SERIAL PRIMARY KEY,
  comments TEXT,
  importance INT CHECK (importance <= 10),
  flat_id INT NOT NULL,

  CONSTRAINT fk_flat_comment_flat FOREIGN KEY (flat_id) REFERENCES flat(id)
);

CREATE TABLE investment_comment (
  id SERIAL PRIMARY KEY,
  comments TEXT,
  importance INT CHECK (importance <= 10),
  investment_id INT NOT NULL,

  CONSTRAINT fk_investment_comment_investment FOREIGN KEY (investment_id) REFERENCES investment(id)
);

-- +goose Down
DROP TABLE IF EXISTS investment_comment;
DROP TABLE IF EXISTS flat_comment;
DROP TABLE IF EXISTS parking_place_status;
DROP TABLE IF EXISTS flat_status;
DROP TABLE IF EXISTS parking_place;
DROP TABLE IF EXISTS flat;
DROP TABLE IF EXISTS investment;
