package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/mattn/go-sqlite3"
	"go.mod/internal/storage/storage"
)

type Storage struct {
	db *sql.DB // Объект подключения к бд
}

func New(storagePath string) (*Storage, error) {
	const op = "storage.sqlite.New" // Имя текущей функции для отслеживания логов и ошибок

	db, err := sql.Open("sqlite3", storagePath) // Подключаем к бд
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	stmt, err := db.Prepare(`
	CREATE TABLE IF NOT EXISTS url(
		id INTEGER PRIMARY KEY,
		alias TEXT NOT NULL UNIQUE, /* запрещает повторение */
		url TEXT NOT NULL
	);
    CREATE INDEX IF NOT EXISTS idx_alias ON url(alias); /* создаем id для alias, что бы было быстрее, легче искать */
    `)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	_, err = stmt.Exec() // Делаем sql запрос
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) SaveURL(urlToSave string, alias string) (int64, error) {
	const op = "storage.sqlite.SaveURL"

	// Подготавливаем запрос
	// Prepare - метод ПОДГОТОВКИ запроса // обсидиан
	stmt, err := s.db.Prepare("INSERT INTO url(url, alias) VALUES(?,?)") // ПОДГОТАВЛИВАЕМ нашу таблицу к ставке( "Вставить в нашу таблицу (ссылку, сокращенную ссылку) значение (?,?)) - будущие запросы"
	if err != nil {
		return 0, fmt.Errorf("%s: prepare statement: %w", op, err)
	}

	// Выполняем запрос
	res, err := stmt.Exec(urlToSave, alias)
	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique { // Смотри внизу
			return 0, fmt.Errorf("%s: %w", op, storage.ErrURLExists)
		}
		return 0, fmt.Errorf("%s: execute statement: %w", op, err)
	}

	// Получаем ID созданной записи
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: failed to get last insert id: %w", op, err)
	}

	// Возвращаем ID
	return id, err
}

// err.(sqlite3.Error) - приводит тип к ошибке
// ExtendedCode == ErrConstraintUnique - расширенный код == Ограничение на ошибку уникальности. т.е. проверка не повторяется ли наш alias

func (s *Storage) GetURL(alias string) (string, error) {
	const op = "storage.sqlite.GetURL"

	stmt, err := s.db.Prepare("SELECT url FROM url WHERE alias = ?")
	if err != nil {
		return "", fmt.Errorf("%s: prepared statement: %w", op, err)
	}

	var resURL string

	err = stmt.QueryRow(alias).Scan(&resURL)
	if errors.Is(err, sql.ErrNoRows) { // Ошибка если не существует ссылки
		return "", storage.ErrURLNotFound
	}

	if err != nil {
		return "", fmt.Errorf("%s: execute statement: %w", op, err)
	}

	return resURL, nil
}

func (s *Storage) DelURL(alias string) error {
	const op = "storage.sqlite.DelURL"

	stmt, err := s.db.Prepare("DELETE FROM url WHERE alias = ?") // Делаем запрос на удаление
	if err != nil {
		return fmt.Errorf("%s: prepared statement: %w ", op, err)
	}

	res, err := stmt.Exec(alias)

	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return fmt.Errorf("%s: %w", op, storage.ErrURLExists)
		}
		return storage.ErrURLNotFound
	}

	execResult, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: rows affected error: %w", op, err)
	}
	if execResult == 0 {
		return fmt.Errorf("%s: 0 lines removed :%w", op, err)
	}

	return nil
}
