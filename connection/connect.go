package connection

import (
	"database/sql"
	"fmt"
	"log"
	_ "github.com/go-sql-driver/mysql"
)

const (
	host     string = "localhost"
	port     string = "3308"
	database string = "db_producao"
	user     string = "root"
	password string = "admin"
)

func connectionSQL() string {

	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=True",
		user, password, host, port, database)
}

func CreateConnectionSQL() *sql.DB {

	dsn := connectionSQL()
	db, err := sql.Open("mysql", dsn)

	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Erro ao conectar no banco: ", err)
	}

	return db
}
