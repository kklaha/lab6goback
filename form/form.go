package form

import (
	"database/sql"
	"fmt"
	"html/template"
	"lab6bakc/cookie"
	"lab6bakc/datab"
	"lab6bakc/models"
	"lab6bakc/utils"
	"lab6bakc/validation"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func ParseForm(r *http.Request) (models.Form, map[string]string) {
	r.ParseForm()
	data := models.Form{
		FIO:          strings.TrimSpace(r.FormValue("fio")),
		PhoneNumber:  strings.TrimSpace(r.FormValue("phone")),
		Email:        strings.TrimSpace(r.FormValue("email")),
		Gender:       strings.TrimSpace(r.FormValue("gender")),
		Favlanguages: r.Form["languages"],
		Biography:    strings.TrimSpace(r.FormValue("biography")),
		Accepted:     r.Form.Has("accepted"),
	}
	birthDate := r.FormValue("birthdate")
	if birthDate != "" {
		date, err := time.Parse("2006-01-02", birthDate)
		if err == nil {
			data.Dateofb = date
		}
	}
	errors := make(map[string]string)
	if err := validation.ValidateFio(data.FIO); err != nil {
		errors["fio"] = err.Error()
	}
	if err := validation.ValidateEmail(data.Email); err != nil {
		errors["email"] = err.Error()
	}
	if err := validation.ValidateGender(data.Gender); err != nil {
		errors["gender"] = err.Error()
	}
	if err := validation.ValiDateOfBirthday(data.Dateofb); err != nil {
		errors["birthdate"] = err.Error()
	}
	if err := validation.ValidateAccept(data.Accepted); err != nil {
		errors["accepted"] = err.Error()
	}
	if err := validation.ValidateBio(data.Biography); err != nil {
		errors["bio"] = err.Error()
	}
	if err := validation.ValidatePhoneNumber(data.PhoneNumber); err != nil {
		errors["phone"] = err.Error()
	}
	if err := validation.ValidateLanguages(data.Favlanguages); err != nil {
		errors["languages"] = err.Error()
	}
	return data, errors
}
func FormHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		redirectPath := os.Getenv("SCRIPT_NAME")
		if redirectPath == "" {
			redirectPath = "/lab5/cgi-bin/jwt.cgi"

		}
		tmpl := template.New("index.html").Funcs(template.FuncMap{
			"contains": func(slice []string, item string) bool {
				for _, s := range slice {
					if s == item {
						return true
					}
				}
				return false
			},
		})

		tmpl, err := tmpl.ParseFiles("/home/u82188/www/lab5/html/index.html")

		if err != nil {
			http.Error(w, "Template parse error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		sessionCookie, _ := cookie.GetSessionTokenCookie(r)
		login, err := datab.ValidateSession(db, sessionCookie)
		isAuth := (err == nil)
		if r.URL.Query().Get("action") == "logout" {
			if isAuth {
				datab.ClearSession(db, login)
				cookie.DeleteSessionTokenCookie(w)
			}
			http.Redirect(w, r, redirectPath, http.StatusSeeOther)
			return
		}

		if r.Method == "GET" {
			var pageData models.PageData
			if r.URL.Query().Get("saved") == "1" {
				pageData.Success = "✅ Данные сохранены!<br>Логин: <b>" + r.URL.Query().Get("login") +
					"</b><br>Пароль: <b>" + r.URL.Query().Get("pass") + "</b>"
			}
			if isAuth {
				pageData.Mode = "edit"
				data, err := datab.GetFormDataByLogin(db, login)
				if err == nil {
					pageData.Data = *data
				}
				if r.URL.Query().Get("updated") == "1" {
					pageData.Success = "✅ Данные успешно обновлены!"
				}
			} else {
				action := r.URL.Query().Get("action")
				if action == "login" {
					pageData.Mode = "login"
					pageData.IsError = (r.URL.Query().Get("err") == "1")
				} else {
					pageData.Data, _ = cookie.GetFormDataFromCookies(r)
					pageData.Errors, _ = cookie.GetErrorsFromCookie(r)
					cookie.DeleteCookie(w, "form_errors")

				}
			}
			tmpl.Execute(w, pageData)
			return
		}
		if r.Method == "POST" {
			if isAuth {
				data, errors := ParseForm(r)
				if len(errors) > 0 {
					page := models.PageData{Mode: "edit", Data: data, Errors: errors}
					tmpl.Execute(w, page)
					return
				}
				if updateErr := datab.UpdateFormByLogin(db, login, data); updateErr != nil {
					http.Error(w, "DB Error", 500)
					return

				}
				http.Redirect(w, r, redirectPath+"?saved=1", http.StatusSeeOther)
				return

			} else {
				action := r.FormValue("action")
				if action == "login" {
					l := r.FormValue("login")
					p := r.FormValue("password")
					hash, err := datab.GetPasswordHash(db, l)
					if err != nil || !utils.VerifyPassword(p, l, hash) {
						http.Redirect(w, r, redirectPath+"?action=login&err=1", http.StatusSeeOther)
						return
					}
					token := utils.GenerateSessionToken()
					datab.CreateSessionByLogin(db, l, token)
					cookie.SetSessionTokenCookie(w, token)
					http.Redirect(w, r, redirectPath, http.StatusSeeOther)
					return
				}

			}

			data, errors := ParseForm(r)
			if len(errors) > 0 {
				if err := cookie.SaveErrorsToCookie(w, errors); err != nil {
					log.Printf("save errors cookie: %v", err)
				}
				if err := cookie.SaveDataToCookies(w, data); err != nil {
					log.Printf("save data cookie: %v", err)
				}
				http.Redirect(w, r, redirectPath, http.StatusSeeOther)
				return
			}
			login := utils.GenerateLogin()
			password := utils.GeneratePassword(8)
			data.PasswordHash = utils.PasswordHashcode(login, password)
			data.Login = login
			if err := datab.SaveToDB(db, &data); err != nil {
				log.Printf("DB save error: %v", err)
				http.Error(w, "Ошибка сохранения", http.StatusInternalServerError)
				return
			}
			cookie.SetSessionTokenCookie(w, data.SessionToken)
			cookie.DeleteCookie(w, "form_data")
			cookie.DeleteCookie(w, "form_errors")
			http.Redirect(w, r, fmt.Sprintf("%s?saved=1&login=%s&pass=%s", redirectPath, login, password), http.StatusSeeOther)
			return
		}
	}

}
