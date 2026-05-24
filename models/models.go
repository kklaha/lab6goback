package models

import (
	"os"
	"time"
)

var PEPPER = os.Getenv("HASH_PEPPER")

const AdminUser = "admin"
const AdminPassword = "AdMIInPAssword8888"

type Form struct {
	FIO            string
	PhoneNumber    string
	Email          string
	Dateofb        time.Time
	Gender         string
	Favlanguages   []string
	Biography      string
	Accepted       bool
	Login          string
	PasswordHash   string
	SessionToken   string
	SessionExpires time.Time
}
type Config struct {
	User     string
	Password string
	Host     string
	Port     string
	DBname   string
}
type PageData struct {
	Data    Form
	Errors  map[string]string
	Success string
	Mode    string
	IsError bool
}
type AdminView struct {
	FIO          string
	UserId       int
	Email        string
	Favlanguages string
	Login        string
}
type LangStat struct {
	Name  string
	Count int
}
