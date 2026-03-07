package db

import (
	"database/sql"
	"os"
)

var db *sql.DB

const schema = `
CREATE TABLE scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(255) NOT NULL DEFAULT "",
	comment TEXT NOT NULL DEFAULT "",
	repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX idx_scheduler_date ON scheduler(date);
`

func Init(dbFile string) error {
	// проверяем наличие файла
	_, err := os.Stat(dbFile)

	install := false
	if err != nil {
		install = true
	}

	// инициализируем БД
	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	// если файла не было, создаём таблицу
	if install {
		_, err = db.Exec(schema)
		if err != nil {
			return err
		}
	}

	return nil
}

// закрываем коннект
func CloseConnect() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
