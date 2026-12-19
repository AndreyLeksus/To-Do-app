package main

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"to-doApp/database"
	"to-doApp/database/repository"
	"to-doApp/model"

	"github.com/labstack/echo/v4"
)

func main() {

	db, err := database.Connect()
	if err != nil {
		fmt.Println(err)
		return
	}

	defer db.Close()

	err = database.CreateUsersTable(db)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = database.CreateTasksTable(db)
	if err != nil {
		fmt.Println(err)
		return
	}

	e := echo.New()

	e.Static("/css", "static/css")
	e.Static("/js", "static/js")
	e.Static("/images", "static/images")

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

	// Регистрация
	api.POST("/sign-up", func(c echo.Context) error {
		login := c.FormValue("name")
		email := c.FormValue("email")
		pass := c.FormValue("password")
		conf := c.FormValue("password2")

		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")

		if login == "" {
			return tmplReg.Execute(c.Response(), model.RegError{
				Login:    login,
				ErrLogin: "Поле логина не может быть пустым",
			})
		}

		if pass == "" {
			return tmplReg.Execute(c.Response(), model.RegError{
				ErrPassword: "Поле пароля не может быть пустым",
			})
		}

		if conf == "" {
			return tmplReg.Execute(c.Response(), model.RegError{
				ErrPassword: "Поле подтверждения пароля не может быть пустым",
			})
		}

		b, err := repository.UserExist(db, login)
		if b {
			return tmplReg.Execute(c.Response(), model.RegError{
				Login:    login,
				ErrLogin: "Аккаунт с таким логином уже существует!",
			})
		}

		if err != nil {
			fmt.Println(err)
			return c.Redirect(http.StatusSeeOther, "/api/sign-up")
		}

		if pass != conf {
			return tmplReg.Execute(c.Response(), model.RegError{
				Login:       login,
				ErrPassword: "Пароли не совпадают!",
			})
		}

		user := model.User{
			Login: login,
			Pass:  pass,
			Email: email,
		}

		err = repository.WriteUser(db, user)
		if err != nil {
			fmt.Println(err)
			return err
		}

		return c.Redirect(http.StatusSeeOther, "/api/sign-in")
	})

	// Вход
	api.GET("/sign-in", func(c echo.Context) error {
		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		return tmplSign.Execute(c.Response(), model.SignError{})
	})

	api.POST("/sign-in", func(c echo.Context) error {
		loginOrEmail := c.FormValue("emailOrLogin")
		pass := c.FormValue("password")
		var id int

		b, err := repository.UserExist(db, loginOrEmail)
		if err != nil {
			fmt.Println(err)
		}

		id, err = repository.GetUserID(db, loginOrEmail)
		if err != nil {
			fmt.Println(err)
		}

		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")

		if !b {
			return tmplSign.Execute(c.Response(), model.SignError{
				Login:    loginOrEmail,
				ErrLogin: "Аккаунт с таким логином или почтой не найден!",
			})
		}

		if b {

			user, err := repository.FindUser(db, id)
			if err != nil {
				fmt.Println(err)
			}

			if user.Pass != pass {
				return tmplSign.Execute(c.Response(), model.SignError{
					Login:       loginOrEmail,
					ErrPassword: "Неверный пароль!",
				})
			}
		}

		return c.Redirect(http.StatusSeeOther, tasksURL(loginOrEmail, "all"))
	})

	// Вкладка 1: Сегодня
	api.GET("/tasks", func(c echo.Context) error {
		login := c.QueryParam("login")
		filter := c.QueryParam("filter")

		if filter == "" {
			filter = "all"
		}

		if login == "" {
			return c.Redirect(http.StatusSeeOther, "/api/sign-in")
		}
		id, _ := repository.GetUserID(db, login)

		b, err := repository.UserExist(db, login)
		if err != nil {
			return err
		}
		if !b {
			return c.Redirect(http.StatusSeeOther, "/api/sign-in")
		}

		individualTasks, err := repository.GetUserTasks(db, id)
		if err != nil {
			return err
		}
		if filter == "active" || filter == "done" {
			individualTasks = GetActiveTasks(individualTasks, filter)
		}
		
		precent := getProgress(individualTasks)

		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		return tmplMain.Execute(c.Response(), model.TaskPage{
			Tasks:  individualTasks,
			Count:  len(individualTasks),
			Login:  login,
			Date:   todayText(),
			Filter: filter,
			Progress: precent,
			
		})
	})

	// Добавление задачи
	api.POST("/tasks", func(c echo.Context) error {
		login := c.FormValue("login")
		title := c.FormValue("title")
		filter := c.FormValue("filter")
		important := c.FormValue("important") == "on"
		category := c.FormValue("list")
		date := c.FormValue("date")
		desc := c.FormValue("description")

		if filter == "" {
			filter = "all"
		}

		userID, _ := repository.GetUserID(db, login)
		individualTasks, err := repository.GetUserTasks(db, userID)
		if err != nil {
			fmt.Println(err)
		}

		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")

		if title == "" {
			return tmplMain.Execute(c.Response(), model.TaskPage{
				Tasks:        individualTasks,
				Count:        len(individualTasks),
				ErrApendTask: "Название задачи не может быть пустым",
				Login:        login,
				Date:         todayText(),
				Filter:       filter,
			})
		}

		if userID == 0 {
			return tmplMain.Execute(c.Response(), model.TaskPage{
				UserID:    userID,
				ErrUserID: "Пользователь не найден!",
			})
		}

		Tasks := model.Task{

			UserID:      userID,
			Title:       title,
			Important:   important,
			Category:    category,
			Date:        date,
			Description: desc,
		}

		repository.AddTask(db, userID, Tasks)

		return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
	})

	// Редактирование задачи
	api.POST("/tasks/:id/edit", func(c echo.Context) error {
		login := c.FormValue("login")
		title := c.FormValue("title")
		desc := c.FormValue("description")
		category := c.FormValue("list")
		date := c.FormValue("date")
		important := c.FormValue("important") == "on"

		userID, err := repository.GetUserID(db, login)

		id, err := strconv.Atoi(c.Param("id"))
		if err == nil && userID != 0 && title != "" {

			newtask := model.Task{
				Title:       title,
				Description: desc,
				Category:    category,
				Date:        date,
				Important:   important,
			}

			repository.UpdTasks(db, id, userID, newtask)

		}

		referer := c.Request().Referer()
		if referer != "" {
			return c.Redirect(http.StatusSeeOther, referer)
		}
		return c.Redirect(http.StatusSeeOther, tasksURL(login, "all"))
	})

	// Удаление (Сегодня)
	api.POST("/tasks/:id/delete", func(c echo.Context) error {
		login := c.FormValue("login")
		userID, _ := repository.GetUserID(db, login)
		filter := c.FormValue("filter")
		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
		}

		err = repository.DeleteTask(db, id, userID)
		if err != nil {
			return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
		}

		return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
	})

	// Выполнено (Сегодня)
	api.POST("/tasks/:id/done", func(c echo.Context) error {
		login := c.FormValue("login")
		userID, _ := repository.GetUserID(db, login)
		filter := c.FormValue("filter")
		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
		}

		err = repository.GetDone(db, id, userID)
		if err != nil {
			return err
		}

		return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
	})

	// Важное (Сегодня)
	api.POST("/tasks/:id/star", func(c echo.Context) error {
		login := c.FormValue("login")
		userid, _ := repository.GetUserID(db, login)
		filter := c.FormValue("filter")
		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userid == 0 {
			return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
		}

		repository.GetImportant(db, id, userid)

		return c.Redirect(http.StatusSeeOther, tasksURL(login, filter))
	})

	// Вкладка 2: Все задачи
	api.GET("/Alltasks", func(c echo.Context) error {
		login := c.QueryParam("login")

		if login == "" {
			return c.Redirect(http.StatusSeeOther, "/api/sign-in")
		}

		Userid, _ := repository.GetUserID(db, login)
		b, err := repository.UserExist(db, login)
		if err != nil {
			return c.Redirect(http.StatusSeeOther, "/api/sign-in")
		}

		if !b {
			return c.Redirect(http.StatusSeeOther, "/api/sign-in")
		}

		individualTasks, err := repository.GetUserTasks(db, Userid)
		if err != nil {
			return err
		}

		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		return tmplAllTask.Execute(c.Response(), model.TaskPage{
			Login: login,
			Date:  todayText(),
			Tasks: individualTasks,
		})
	})

	api.POST("/Alltasks/:id/delete", func(c echo.Context) error {
		login := c.FormValue("login")
		userID, _ := repository.GetUserID(db, login)

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, AlltasksURL(login))
		}

		repository.DeleteTask(db, id, userID)
		return c.Redirect(http.StatusSeeOther, AlltasksURL(login))
	})

	api.POST("/Alltasks/:id/done", func(c echo.Context) error {
		login := c.FormValue("login")
		userID, _ := repository.GetUserID(db, login)

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, AlltasksURL(login))
		}

		repository.GetDone(db, id, userID)

		return c.Redirect(http.StatusSeeOther, AlltasksURL(login))
	})

	api.POST("/Alltasks/:id/star", func(c echo.Context) error {
		login := c.FormValue("login")
		userid, _ := repository.GetUserID(db, login)

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userid == 0 {
			return c.Redirect(http.StatusSeeOther, AlltasksURL(login))
		}

		repository.GetImportant(db, id, userid)

		return c.Redirect(http.StatusSeeOther, AlltasksURL(login))
	})

	// Вкладка 3: Важные
	api.GET("/importantTasks", func(c echo.Context) error {
		login := c.QueryParam("login")
		if login == "" {
			return c.Redirect(http.StatusSeeOther, "/api/sign-in")
		}

		b, err := repository.UserExist(db, login)
		if err != nil {
			return c.Redirect(http.StatusSeeOther, "/api/sign-in")

		}

		if !b {
			return c.Redirect(http.StatusSeeOther, "/api/sign-in")
		}

		userId, _ := repository.GetUserID(db, login)

		importantTasks, err := repository.GetImportantTasks(db, userId)
		if err != nil {
			return c.Redirect(http.StatusSeeOther, "/api/sign-in")
		}

		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		return tmplImportant.Execute(c.Response(), model.TaskPage{
			Login: login,
			Date:  todayText(),
			Tasks: importantTasks,
		})
	})

	api.POST("/importantTasks/:id/done", func(c echo.Context) error {
		login := c.FormValue("login")
		userID, _ := repository.GetUserID(db, login)
		filter := c.FormValue("filter")
		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
		}

		err = repository.GetDone(db, id, userID)
		if err != nil {
			fmt.Println("flag1", err)
		}

		return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
	})

	api.POST("/importantTasks/:id/delete", func(c echo.Context) error {
		login := c.FormValue("login")
		userID, _ := repository.GetUserID(db, login)
		filter := c.FormValue("filter")
		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userID == 0 {
			return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
		}

		repository.DeleteTask(db, id, userID)

		return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
	})

	api.POST("/importantTasks/:id/star", func(c echo.Context) error {
		login := c.FormValue("login")
		userid, _ := repository.GetUserID(db, login)
		filter := c.FormValue("filter")
		if filter == "" {
			filter = "all"
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || userid == 0 {
			return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
		}

		repository.GetImportant(db, id, userid)

		return c.Redirect(http.StatusSeeOther, importantTasksUrl(login, filter))
	})

	e.Start(":8080")
}

func tasksURL(login, filter string) string {
	u := "/api/tasks?login=" + url.QueryEscape(login)
	if filter != "" {
		u += "&filter=" + url.QueryEscape(filter)
	}
	return u
}

func AlltasksURL(login string) string {
	return "/api/Alltasks?login=" + url.QueryEscape(login)
}

func importantTasksUrl(login, filter string) string {
	u := "/api/importantTasks?login=" + url.QueryEscape(login)
	if filter != "" {
		u += "&filter=" + url.QueryEscape(filter)
	}
	return u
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
		if filter == "active" && !v.Done {
			res = append(res, v)
		}
		if filter == "done" && v.Done {
			res = append(res, v)
		}
	}
	return res
}

func getProgress(tasks []model.Task) int {
	if len(tasks) == 0 {
		return 0

	}

	var doneTasks int

	var res int

	for _, v := range tasks {
		if v.Done {
			doneTasks++
		}

	}

	res = (100 * doneTasks) / len(tasks)

	return res
}
