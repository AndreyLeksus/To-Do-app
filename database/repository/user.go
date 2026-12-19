package repository

import (
	"database/sql"
	"to-doApp/model"
)

func WriteUser(db *sql.DB, user model.User) error {

	query := `
	 	INSERT INTO users(login, pass, email)
		VALUES(?,?,?)
	`

	_, err := db.Exec(query, user.Login, user.Pass, user.Email)
	if err != nil {
		return err
	}

	return nil

}

func UserExist(db *sql.DB, login string) (bool, error) {
	var id int

	query := `
		SELECT id
		FROM users
		WHERE login = ?
	`

	err := db.QueryRow(query, login).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}

		return false, err
	}

	return true, nil

}

func GetUserID(db *sql.DB, login string) (int, error) {
	var id int
	query := `
		SELECT id 
		FROM users
		WHERE login = ?
	`

	err := db.QueryRow(query, login).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}

		return 0, err
	}

	return id, nil
}

func FindUser(db *sql.DB, id int)(model.User, error){
	var login string
	var pass string

	query := `
		SELECT login, pass
		FROM users
		WHERE id = ?
	`

	err := db.QueryRow(query, id).Scan(
		&login,
		&pass,
	)
	if err != nil{
		if err == sql.ErrNoRows{
			return model.User{}, nil
		}

		return model.User{}, err
	}

	user := model.User{
		Login: login,
		Pass: pass,
	}

	return user, nil
}
