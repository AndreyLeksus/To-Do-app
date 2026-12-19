package repository

import (
	"database/sql"
	"fmt"
	"to-doApp/model"
)

func AddTask(db *sql.DB, user_id int, task model.Task) error {
	query := `
		INSERT INTO tasks(user_id, title, done, important, category, date, description)
		VALUES(?,?,?,?,?,?,?)
	`

	_, err := db.Exec(query, user_id, task.Title, task.Done, task.Important, task.Category, task.Date, task.Description)
	if err != nil {
		return err
	}

	return nil
}

func GetUserTasks(db *sql.DB, id int) (tasks []model.Task, err error) {

	query := `
	 SELECT id, title, done, important, category, date, description
	 FROM tasks
	 WHERE user_id = ?
	 ORDER BY done ASC
	`

	rows, err := db.Query(query, id)
	if err != nil {
		return tasks, err
	}

	defer rows.Close()

	for rows.Next() {
		var task model.Task

		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Done,
			&task.Important,
			&task.Category,
			&task.Date,
			&task.Description,
		)

		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	return tasks, rows.Err()
}

// func UpdtasksTitle(db *sql.DB, oldTitle, newTtile string) error {
// 	query := `
// 		UPDATE tasks
// 		SET title = ?
// 		WHERE title = ?
// 	`

// 	_, err := db.Exec(query, newTtile, oldTitle)
// 	if err != nil {
// 		return err
// 	}

// 	return nil
// }

// func UpdtasksDesc(db *sql.DB, oldDesc, newDesc string) error {
// 	query := `
// 		UPDATE tasks
// 		SET description = ?
// 		WHERE description = ?
// 	`

// 	_, err := db.Exec(query, newDesc, oldDesc)
// 	if err != nil {
// 		return err
// 	}

// 	return nil
// }

func UpdTasks(db *sql.DB, id, userID int, newtask model.Task) error {
	query := `
		UPDATE tasks
		SET title = ?,
		description = ?,
		category = ?,
		date = ?,
		done = ?,
		important = ?
		WHERE id = ? AND user_id = ?
	`

	_, err := db.Exec(query, newtask.Title, newtask.Description, newtask.Category, newtask.Date, newtask.Done, newtask.Important, id, userID)
	if err != nil {
		return err
	}

	return nil
}

func FindTask(db *sql.DB, id int) (task model.Task, err error) {
	var title string
	var desc string
	var category string
	var date string
	var done bool
	var important bool

	query := `
		SELECT title, description, category, date, done, important
		FROM tasks
		WHERE id = ?
	`

	err = db.QueryRow(query, title, desc, category, date, done, important).Scan(
		&title,
		&desc,
		&category,
		&date,
		&done,
		&important,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return model.Task{}, nil
		}

		return model.Task{}, err
	}

	task = model.Task{
		Title:       title,
		Description: desc,
		Category:    category,
		Date:        date,
		Done:        done,
		Important:   important,
	}

	return task, nil
}

func DeleteTask(db *sql.DB, id, userID int) error {
	query := `
		DELETE FROM tasks
		WHERE id = ? AND user_id = ?
	`

	_, err := db.Exec(query, id, userID)
	if err != nil {
		return err
	}

	return nil
}

func GetDone(db *sql.DB, id, userId int) error {
	query := `
		 UPDATE tasks
		 SET done = NOT done
		 WHERE id = ? AND user_id = ?
	`

	_, err := db.Exec(query, id, userId)
	if err != nil {
		return err
	}

	return nil
}

func GetImportant(db *sql.DB, id, userId int) error {
	query := `
		 UPDATE tasks
		 SET important = NOT important
		 WHERE id = ? AND user_id = ?
	`

	_, err := db.Exec(query, id, userId)
	if err != nil {
		return err
	}

	return nil
}

func GetImportantTasks(db *sql.DB, userId int) (tasks []model.Task, err error) {

	query := `
		SELECT id, title, done, important, category, date, description
	 	FROM tasks
		WHERE user_id = ? AND important = TRUE
	`

	rows, err := db.Query(query, userId)
	if err != nil {
		fmt.Println(err)
		return []model.Task{}, err
	}

	defer rows.Close()

	for rows.Next() {
		var task model.Task

		err := rows.Scan(
			&task.ID, 
			&task.Title,
			&task.Done,
			&task.Important,
			&task.Category,
			&task.Date,
			&task.Description,
		)

		if err != nil {
			fmt.Println("flag2")
			return []model.Task{}, err
		}

		tasks = append(tasks, task)
	}

	return tasks, rows.Err()
}



func SortedByDone(db *sql.DB, userid int)error{
	query := `
		SELECT * FROM tasks
		WHERE user_id = ?
		ORDER BY done ASC
	`


	_, err := db.Exec(query, userid)
	if err  != nil{
		return err
	}


	return nil
}