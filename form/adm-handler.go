package form

import (
	"database/sql"
	"html/template"
	"lab6bakc/datab"
	"lab6bakc/models"
	"lab6bakc/utils"
	"log"
	"net/http"
	"os"
	"strconv"
)

func AdminHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		redirectPath := os.Getenv("SCRIPT_NAME")
		if redirectPath == "" {
			redirectPath = "/lab6/cgi-bin/admin.cgi"
		}
		adminURL := redirectPath + "/admin"
		adminCookie, err := r.Cookie("admin_auth")
		isAdmin := (err == nil && adminCookie.Value == "true")

		if !isAdmin {

			if r.Method == "POST" {
				login := r.FormValue("login")
				password := r.FormValue("password")

				if utils.CheckAdminCredentials(login, password) {
					http.SetCookie(w, &http.Cookie{
						Name:     "admin_auth",
						Value:    "true",
						Path:     "/",
						MaxAge:   3600, // 1 час
						HttpOnly: true,
					})

					http.Redirect(w, r, adminURL, http.StatusSeeOther)
					return
				} else {
					renderLoginForm(w, "Неверный логин или пароль")
					return
				}
			}

			renderLoginForm(w, "")
			return
		}

		if r.URL.Query().Get("action") == "logout" {
			http.SetCookie(w, &http.Cookie{
				Name:     "admin_auth",
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: true,
			})
			http.Redirect(w, r, redirectPath, http.StatusSeeOther)
			return
		}

		renderAdminTable(db, w, r, adminURL)
	}
}
func renderLoginForm(w http.ResponseWriter, errorMsg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	html := `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <title>Вход администратора</title>
    <style>
        body { font-family: sans-serif; background: #1a1a2e; color: white; display: flex; justify-content: center; align-items: center; height: 100vh; margin: 0; }
        .box { background: #16213e; padding: 40px; border-radius: 10px; box-shadow: 0 0 20px rgba(0,0,0,0.5); width: 300px; text-align: center; border: 1px solid #2a2a4a; }
        h2 { color: #e94560; margin-top: 0; }
        input { width: 90%; padding: 10px; margin: 10px 0; border-radius: 5px; border: none; background: #0f3460; color: white; }
        button { width: 100%; padding: 10px; background: #e94560; color: white; border: none; border-radius: 5px; cursor: pointer; font-weight: bold; }
        button:hover { background: #ff6b6b; }
        .err { color: #ff6b6b; margin-bottom: 15px; font-size: 0.9em; }
        a { color: #aaa; text-decoration: none; display: block; margin-top: 15px; font-size: 0.9em; }
    </style>
</head>
<body>
    <div class="box">
        <h2>👑 Вход для админа</h2>
        {{if .Error}}<div class="err">{{.Error}}</div>{{end}}
        <form method="POST" action="">
            <input type="text" name="login" placeholder="Логин" required>
            <input type="password" name="password" placeholder="Пароль" required>
            <button type="submit">Войти</button>
        </form>
        <a href="/">← На главную</a>
    </div>
</body>
</html>`

	t := template.Must(template.New("login").Parse(html))
	t.Execute(w, struct{ Error string }{Error: errorMsg})
}
func renderAdminTable(db *sql.DB, w http.ResponseWriter, r *http.Request, adminURL string) {
	tmpl := template.Must(template.ParseFiles("/home/u82188/www/lab6/html/admin.html"))

	if r.Method == "GET" {
		users, err := datab.GetAllUsers(db)
		if err != nil {
			log.Printf("Ошибка загрузки пользователей: %v", err)
			http.Error(w, "DB Error", 500)
			return
		}

		stats, err := datab.GetLanguagesStat(db)
		if err != nil {
			stats = []models.LangStat{}
		}

		editField := r.URL.Query().Get("edit_field")
		editUID, _ := strconv.Atoi(r.URL.Query().Get("edit_uid"))

		data := struct {
			Users        []models.AdminView
			Stats        []models.LangStat
			Msg          string
			EditingUID   int
			EditingField string
		}{
			Users:        users,
			Stats:        stats,
			EditingUID:   editUID,
			EditingField: editField,
		}

		msg := r.URL.Query().Get("msg")
		if msg == "deleted" {
			data.Msg = "deleted"
		}
		if msg == "updated" {
			data.Msg = "updated"
		}
		if msg == "error" {
			data.Msg = "error"
		}

		tmpl.Execute(w, data)
		return
	}
	if r.Method == "POST" {
		action := r.FormValue("action")
		uidS := r.FormValue("user_id")
		uid, err := strconv.Atoi(uidS)
		if err != nil {
			http.Error(w, "Invalid ID", 400)
			return
		}

		if action == "delete" && uid > 0 {
			datab.DeleteUserByID(db, uid)
			http.Redirect(w, r, adminURL+"?msg=deleted", http.StatusSeeOther)
			return
		}

		if action == "update_field" && uid > 0 {
			field := r.FormValue("field")
			value := r.FormValue("value")
			err := datab.UpdateUserField(db, uid, field, value)

			status := "updated"
			if err != nil {
				status = "error"
			}
			http.Redirect(w, r, adminURL+"?msg="+status, http.StatusSeeOther)
			return
		}
	}
}
