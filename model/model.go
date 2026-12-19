package model

type RegError struct {
	Login       string
	Email       string
	ErrLogin    string
	ErrPassword string
	ErrEmail    string
}

type SignError struct {
	Login       string
	ErrLogin    string
	ErrPassword string
}

type User struct {
	ID    int
	Login string
	Pass  string
	Email string
}

type Task struct {
	ID          int
	UserID      int
	Title       string
	Done        bool
	Important   bool
	Category    string
	Date        string
	Description string
}

type TaskPage struct {
	Tasks        []Task
	ErrApendTask string
	ErrUserID    string
	Count        int
	Login        string
	UserID       int
	Date         string
	Filter       string
	ActiveTasks  []Task
	Progress     int
}
