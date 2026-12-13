package main

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"to-doApp/model"
	"to-doApp/storage"

	"github.com/labstack/echo/v4"
)

func main() {

	err, nextID := storage.LoadNextID("NextID.json")
	if err != nil {
		fmt.Println(err)
	}
	if nextID < 1 {
		nextID = 1
	}

	var Users []model.User

	err, Users = storage.LoadUsers("Users.json")
	if err != nil {
		fmt.Println(err)
		fmt.Println("Загрузка пользователей не прошла!")
		return
	}

	var Tasks []model.Task

	err, Tasks = storage.LoadTasks("Tasks.json")
	if err != nil {
		fmt.Println(err)
		fmt.Println("Загрузка задач не прошла!")
		return
	}

	for _, t := range Tasks {
		if t.ID >= nextID {
			nextID = t.ID + 1
		}
	}

	e := echo.New()

	e.Static("/css", "static/css")

	tmplReg := template.Must(template.ParseFiles("template/pages/sign-up.html"))

	tmplSign := template.Must(template.ParseFiles("template/pages/sign-in.html"))

	tmplMain := template.Must(template.ParseFiles("template/main-page.html"))

	tmplAllTask := template.Must(template.ParseFiles("template/all-task.html"))

	tmplImportant := template.Must(template.ParseFiles("template/important.html"))

	api := e.Group("/api")

	api.GET("/sign-up", func(c echo.Context) error {
		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		return tmplReg.Execute(c.Response(), model.RegError{})
	})

	e.GET("/", func(c echo.Context) error {
		return c.Redirect(http.StatusSeeOther, "/api/sign-in")
	})

	// регистрация

	api.POST("/sign-up", func(c echo.Context) error {
		login := c.FormValue("name")
		email := c.FormValue("email")
		pass := c.FormValue("password")

		conf := c.FormValue("password2")

		if login == "" {
			c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")

			return tmplReg.Execute(c.Response(), model.RegError{
				Login:    login,
				ErrLogin: "Поле логина не может быть пустым",
			})
		}

		if pass == "" {
			c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")

			return tmplReg.Execute(c.Response(), model.RegError{
				ErrPassword: "Поле пароля не может быть пустым",
			})
		}

		if conf == "" {
			return tmplReg.Execute(c.Response(), model.RegError{
				ErrPassword: "поле подтверждение пароля не может быть пустым",
			})
		}

		for _, v := range Users {
			if login == v.Login {
				c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")

				return tmplReg.Execute(c.Response(), model.RegError{
					Login:    login,
					ErrLogin: "Аккаунт с таким логином уже существует!",
				})
			}
		}

		if pass != conf {
			c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")

			return tmplReg.Execute(c.Response(), model.RegError{
				Login:       login,
				ErrPassword: "Пароли не совпадают!",
			})
		}

		user := model.User{
			ID:    len(Users) + 1,
			Login: login,
			Pass:  pass,
			Email: email,
		}

		Users = append(Users, user)
		storage.SaveUsers("Users.json", Users)

		return c.Redirect(http.StatusSeeOther, "/api/sign-in")
	})

	// ВХОД

	api.GET("/sign-in", func(c echo.Context) error {
		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		return tmplSign.Execute(c.Response(), model.SignError{})
	})

	api.POST("/sign-in", func(c echo.Context) error {
		loginOrEmail := c.FormValue("emailOrLogin")
		pass := c.FormValue("password")

		found := findUser(Users, loginOrEmail)

		if found == nil {
			c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")

			return tmplSign.Execute(c.Response(), model.SignError{
				Login:    loginOrEmail,
				ErrLogin: "Аккаунт с таким логином или почтой не найден!",
			})
		}

		if found.Pass != pass {
			c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")

			return tmplSign.Execute(c.Response(), model.SignError{
				Login:       loginOrEmail,
				ErrPassword: "Неверный пароль!",
			})
		}

		return c.Redirect(http.StatusSeeOther, tasksURL(found.Login, ""))
	})

	// Список задач
	api.GET("/tasks", func(c echo.Context) error {
		login := c.QueryParam("login")
		filter := c.QueryParam("filter")

		if filter == "" {
			filter = "all"
		}

		if login == "" {
			return c.Redirect(http.StatusSeeOther, "/api/sign-in")
		}
		found := findUser(Users, login)
		if found == nil {
			return c.Redirect(http.StatusSeeOther, "/api/sign-in")
		}

		individualTasks := GetOwnerTasks(Tasks, found.ID)

		if filter == "all" {
			return tmplMain.Execute(c.Response(), model.TaskPage{
				Tasks:  individualTasks,
				Count:  len(individualTasks),
				Login:  login,
				Date:   todayText(),
				Filter: filter,
			})
		}

		if filter == "active" {
			individualTasks = GetActiveTasks(individualTasks, filter)

			return tmplMain.Execute(c.Response(), model.TaskPage{
				Tasks:  individualTasks,
				Count:  len(individualTasks),
				Login:  login,
				Date:   todayText(),
				Filter: filter,
			})
		}

		if filter == "done" {
			individualTasks = GetActiveTasks(individualTasks, filter)

			return tmplMain.Execute(c.Response(), model.TaskPage{
				Tasks:  individualTasks,
				Count:  len(individualTasks),
				Login:  login,
				Date:   todayText(),
				Filter: filter,
			})
		}

		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")

		return tmplMain.Execute(c.Response(), model.TaskPage{
			Tasks:  individualTasks,
			Count:  len(individualTasks),
			Login:  login,
			Date:   todayText(),
			Filter: filter,
		})
	})

	// Добавление задачи
	api.POST("/tasks", func(c echo.Context) error {
		login := c.FormValue("login")
		title := c.FormValue("title")
		filter := c.FormValue("filter")

		if filter == "" {
			filter = "all"
		}

		userID := GetUserID(login, Users)

		individualTasks := GetOwnerTasks(Tasks, userID)

		if title == "" {
			return tmplMain.Execute(c.Response(), model.TaskPage{
				Tasks:        individualTasks,
				Count:        len(individualTasks),
				ErrApendTask: "Название Задачи не может быть пустым",
				Login:        login,
				Date:         todayText(),
			})
		}

		if userID == 0 {
			return tmplMain.Execute(c.Response(), model.TaskPage{
				UserID:    userID,
				ErrUserID: "Пользователь не найден!",
			})
		}

		Tasks = append(Tasks, model.Task{
			ID:     nextID,
			UserID: userID,
			Title:  title,
		})

		nextID++

		storage.SaveTasks("Tasks.json", Tasks)

		if err := storage.SaveNextID("NextID.json", nextID); err != nil {
			fmt.Println(err)
		}

		return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
	})

	// Удаление

	api.POST("/tasks/:id/delete", func(c echo.Context) error {
		login := c.FormValue("login")
		userID := GetUserID(login, Users)
		filter := c.FormValue("filter")

		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
		}

		for i, v := range Tasks {
			if v.ID == id && v.UserID == userID {
				Tasks = append(Tasks[:i], Tasks[i+1:]...)
				break
			}
		}

		storage.SaveTasks("Tasks.json", Tasks)

		return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
	})

	// Отметка «выполнено»

	api.POST("/tasks/:id/done", func(c echo.Context) error {
		login := c.FormValue("login")
		userID := GetUserID(login, Users)
		filter := c.FormValue("filter")

		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
		}

		for i, v := range Tasks {
			if v.ID == id && v.UserID == userID {
				Tasks[i].Done = c.FormValue("done") == "on"
				break
			}
		}

		storage.SaveTasks("Tasks.json", Tasks)

		return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
	})

	
	api.POST("/tasks/:id/star", func(c echo.Context) error {
		login := c.FormValue("login")
		userid := GetUserID(login, Users)
		filter := c.FormValue("filter")

		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userid == 0 {
			return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
		}

		for i, v := range Tasks {

			if Tasks[i].Important && id == v.ID && userid == v.UserID {
				Tasks[i].Important = false
				break
			}

			if id == v.ID && v.UserID == userid {
				Tasks[i].Important = true
				break
			}

		}

		storage.SaveTasks("Tasks.json", Tasks)

		return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))

	})


	// ВСЕ ЗАДАЧИ
	api.GET("/Alltasks", func(c echo.Context) error {
		login := c.QueryParam("login")

		id := GetUserID(login, Users)
		individualTasks := GetOwnerTasks(Tasks, id)

		return tmplAllTask.Execute(c.Response(), model.TaskPage{
			Login: login,
			Date:  todayText(),
			Tasks: individualTasks,
		})
	})

	api.POST("/Alltasks/:id/delete", func(c echo.Context) error {
		login := c.FormValue("login")
		userID := GetUserID(login, Users)
		filter := c.FormValue("filter")

		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
		}

		for i, v := range Tasks {
			if v.ID == id && v.UserID == userID {
				Tasks = append(Tasks[:i], Tasks[i+1:]...)
				break
			}
		}

		storage.SaveTasks("Tasks.json", Tasks)

		return c.Redirect(http.StatusSeeOther, AlltasksURL(login))
	})

	api.POST("/Alltasks/:id/done", func(c echo.Context) error {
		login := c.FormValue("login")
		userID := GetUserID(login, Users)
		filter := c.FormValue("filter")

		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
		}

		for i, v := range Tasks {
			if v.ID == id && v.UserID == userID {
				Tasks[i].Done = c.FormValue("done") == "on"
				break
			}
		}

		storage.SaveTasks("Tasks.json", Tasks)

		return c.Redirect(http.StatusSeeOther, AlltasksURL(login))
	})

		api.POST("/Alltasks/:id/star", func(c echo.Context) error {
		login := c.FormValue("login")
		userid := GetUserID(login, Users)
		filter := c.FormValue("filter")

		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userid == 0 {
			return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
		}

		for i, v := range Tasks {

			if Tasks[i].Important && id == v.ID && userid == v.UserID {
				Tasks[i].Important = false
				break
			}

			if id == v.ID && v.UserID == userid {
				Tasks[i].Important = true
				break
			}

		}

		storage.SaveTasks("Tasks.json", Tasks)

		return c.Redirect(http.StatusSeeOther, AlltasksURL(login))

	})

	// добавление в избранное

	api.GET("/importantTasks", func(c echo.Context) error {
		login := c.QueryParam("login")

		id := GetUserID(login, Users)

		individualTasks := GetOwnerTasks(Tasks, id)

		importantTasks := GetImportantTasks(individualTasks)

		return tmplImportant.Execute(c.Response(), model.TaskPage{
			Login: login,
			Tasks: importantTasks,
		})

	})

	api.POST("/importantTasks/:id/done", func(c echo.Context) error {
		login := c.FormValue("login")
		userID := GetUserID(login, Users)
		filter := c.FormValue("filter")

		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
		}

		for i, v := range Tasks {
			if v.ID == id && v.UserID == userID {
				Tasks[i].Done = c.FormValue("done") == "on"
				break
			}
		}

		storage.SaveTasks("Tasks.json", Tasks)

		return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
	})

	api.POST("/importantTasks/:id/delete", func(c echo.Context) error {
		login := c.FormValue("login")
		userID := GetUserID(login, Users)
		filter := c.FormValue("filter")

		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
		}

		for i, v := range Tasks {
			if v.ID == id && v.UserID == userID {
				Tasks = append(Tasks[:i], Tasks[i+1:]...)
				break
			}
		}

		storage.SaveTasks("Tasks.json", Tasks)

		return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
	})

	api.POST("/importantTasks/:id/star", func(c echo.Context) error {
		login := c.FormValue("login")
		userid := GetUserID(login, Users)
		filter := c.FormValue("filter")

		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userid == 0 {
			return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
		}

		for i, v := range Tasks {

			if Tasks[i].Important && id == v.ID && userid == v.UserID {
				Tasks[i].Important = false
				break
			}

			if id == v.ID && v.UserID == userid {
				Tasks[i].Important = true
				break
			}

		}

		storage.SaveTasks("Tasks.json", Tasks)

		return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))

	})

	e.Start(":8080")

}

func findUser(users []model.User, loginOrEmail string) *model.User {
	if loginOrEmail == "" {
		return nil
	}

	for i, v := range users {
		if loginOrEmail == v.Login || loginOrEmail == v.Email {
			return &users[i]
		}
	}

	return nil
}

func tasksURL(login, filter string) string {
	u := "/api/tasks?login=" + url.QueryEscape(login)
	if filter != "" {
		u += "&filter=" + url.QueryEscape(filter)
	}

	return u
}

func AlltasksURL(login string) string {
	u := "/api/Alltasks?login=" + url.QueryEscape(login)

	return u
}

func importantTasksUrl(login, filter string) string {
	u := "/api/importantTasks?login=" + url.QueryEscape(login)
	if filter != "" {
		u += "&filter=" + url.QueryEscape(filter)
	}
	return u
}

func GetUserID(userLogin string, users []model.User) int {
	for _, v := range users {
		if userLogin == v.Login {
			return v.ID
		}
	}

	return 0
}

func GetOwnerTasks(tasks []model.Task, userID int) []model.Task {
	var IndividTasks []model.Task

	for _, v := range tasks {
		if userID == v.UserID {
			IndividTasks = append(IndividTasks, v)
		}
	}

	return IndividTasks
}

var weekdays = [...]string{
	"Воскресенье", "Понедельник", "Вторник", "Среда",
	"Четверг", "Пятница", "Суббота",
}

var months = [...]string{
	"января", "февраля", "марта", "апреля", "мая", "июня",
	"июля", "августа", "сентября", "октября", "ноября", "декабря",
}

func todayText() string {
	now := time.Now()
	return fmt.Sprintf("%s, %d %s",
		weekdays[now.Weekday()], now.Day(), months[now.Month()-1])
}

func GetActiveTasks(Tasks []model.Task, filter string) []model.Task {

	if filter != "active" && filter != "done" {
		return Tasks
	}

	var res []model.Task

	for _, v := range Tasks {
		if filter == "active" && v.Done == false {
			res = append(res, v)
		}

		if filter == "done" && v.Done == true {
			res = append(res, v)
		}

	}
	return res
}

func GetImportantTasks(tasks []model.Task) []model.Task {
	var importantTasks []model.Task

	for _, v := range tasks {
		if v.Important == true {
			importantTasks = append(importantTasks, v)
		}
	}

	return importantTasks
}
