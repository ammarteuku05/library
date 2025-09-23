
-- +migrate Up
CREATE TABLE IF NOT EXISTS books (
  id VARCHAR(36) PRIMARY KEY,
  status VARCHAR(50),
  title VARCHAR(255),
  year_of_publication INT,
  isbn VARCHAR(100),
  description TEXT,
  genre VARCHAR(100),
  pages INT,
  language VARCHAR(50),
  publisher VARCHAR(100),
  amount INT,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at INT NULL
);
CREATE UNIQUE INDEX idx_books_isbn ON books (isbn);
-- +migrate Down
