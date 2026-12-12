package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"to-doApp/model"
)

// ПОЛЬЗОВАТЕЛЬ
func SaveUsers(path string, users []model.User) error {
	file, err := json.MarshalIndent(users, "    ", "")
	if err != nil {
		return err
	}

	err = os.WriteFile(path, file, 0644)
	if err != nil {
		return err
	}

	fmt.Println("Сохранение пользователей прошло успешно")
	return nil
}

func LoadUsers(path string) (error, []model.User) {
	var users []model.User

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, []model.User{}
		}
	}

	err = json.Unmarshal(data, &users)
	if err != nil {
		return err, nil
	}

	return nil, users
}

// Задачи

func SaveTasks(path string, tasks []model.Task) error {

	file, err := json.MarshalIndent(tasks, "    ", "")
	if err != nil {
		return err
	}

	err = os.WriteFile(path, file, 0644)
	if err != nil {
		return err
	}

	fmt.Println("Сохранение задачи прошло успешно!")
	return nil
}

func LoadTasks(path string) (error, []model.Task) {
	var tasks []model.Task

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, []model.Task{}
		}
	}

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return err, nil
	}

	return nil, tasks
}

// ID для задач

func SaveNextID(path string, id int) error {
	file, err := json.MarshalIndent(id, "", "")
	if err != nil {
		return err
	}

	err = os.WriteFile(path, file, 0644)
	if err != nil {
		return err
	}

	return nil
}

func LoadNextID(path string) (error, int) {
	var id int

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, 0
		}
	}

	err = json.Unmarshal(data, &id)


	return nil, id
}
