package datab

import (
	"database/sql"
	"fmt"
	"lab6bakc/models"
	"lab6bakc/utils"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectToDB() (*sql.DB, error) {
	cfg := models.Config{
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		DBname:   os.Getenv("DB_NAME"),
	}
	if cfg.User == "" {
		return nil, fmt.Errorf("Пустое имя пользователя")
	}
	if cfg.Password == "" {
		return nil, fmt.Errorf("Пароль не может быть пустым")
	}
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	if cfg.Port == "" {
		cfg.Port = "3306"
	}
	if cfg.DBname == "" {
		cfg.DBname = cfg.User
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&tls=false", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBname)
	DB, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := DB.Ping(); err != nil {
		DB.Close()
		return nil, err
	}
	return DB, nil

}
func SaveToDB(db *sql.DB, data *models.Form) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec(`
		INSERT INTO form (user_FIO,phonenumb,email,dateofb,gender,biography,accepted) VALUES(?,?,?,?,?,?,?)
		`, data.FIO, data.PhoneNumber, data.Email, data.Dateofb, data.Gender, data.Biography, data.Accepted)
	if err != nil {
		return err
	}
	user_ID, err := result.LastInsertId()
	if err != nil {
		return err
	}
	for _, lang := range data.Favlanguages {
		_, err := tx.Exec(`
		INSERT INTO languages(user_id,language) VALUES(?,?)
		`, user_ID, lang)
		if err != nil {
			return err
		}
	}
	token := utils.GenerateSessionToken()
	expires := time.Now().Add(24 * time.Hour)
	_, err = tx.Exec(`INSERT INTO users (user_id,login,password_hashcode,session_token,session_expires) VALUES(?,?,?,?,?)
	`, user_ID, data.Login, data.PasswordHash, token, expires)
	if err != nil {
		return err
	}
	data.SessionToken = token
	data.SessionExpires = expires
	return tx.Commit()
}
func ValidateSession(db *sql.DB, token string) (string, error) {
	if token == "" {
		return "", fmt.Errorf("Пустой токен")
	}
	var login string
	var expires time.Time
	err := db.QueryRow(`SELECT login,session_expires from users WHERE session_token=?`, token).Scan(&login, &expires)
	if err != nil {
		return "", fmt.Errorf("querry session %w", err)
	}
	if time.Now().After(expires) {
		return "", fmt.Errorf("session expired")
	}
	return login, nil
}
func GetPasswordHash(db *sql.DB, login string) (string, error) {
	var hash string
	err := db.QueryRow(`SELECT password_hashcode from users WHERE login=?`, login).Scan(&hash)
	if err != nil {
		return "", fmt.Errorf("empty password")
	}
	return hash, nil
}
func CreateSessionByLogin(db *sql.DB, login, newToken string) error {
	expires := time.Now().Add(24 * time.Hour)
	_, err := db.Exec(`UPDATE users SET session_token = ?, session_expires = ? WHERE login = ?`,
		newToken, expires, login)
	return err
}
func ClearSession(db *sql.DB, login string) error {
	_, err := db.Exec(`UPDATE users SET session_token=NULL,session_expires=NULL WHERE login=? `, login)
	return err
}
func GetFormDataByLogin(db *sql.DB, login string) (*models.Form, error) {
	f := &models.Form{}
	err := db.QueryRow(`SELECT f.user_FIO,f.phonenumb,f.email,f.dateofb,f.gender,f.biography,f.accepted
	FROM form f
	 JOIN users u ON f.user_id=u.user_id WHERE u.login=?`, login).Scan(&f.FIO, &f.PhoneNumber, &f.Email, &f.Dateofb, &f.Gender, &f.Biography, &f.Accepted)
	if err != nil {
		return nil, fmt.Errorf("get from %w", err)
	}
	rows, err := db.Query(`SELECT l.language FROM languages l JOIN users u ON l.user_id=u.user_id WHERE u.login=?`, login)
	if err != nil {
		return nil, fmt.Errorf("query err %w", err)
	}
	defer rows.Close()
	f.Favlanguages = []string{}
	for rows.Next() {
		var lang string
		if err := rows.Scan(&lang); err != nil {
			return nil, fmt.Errorf("rows error %w", err)
		}
		f.Favlanguages = append(f.Favlanguages, lang)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return f, nil
}
func UpdateFormByLogin(db *sql.DB, login string, data models.Form) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`UPDATE form SET user_FIO=?,phonenumb=?,email=?,dateofb=?,gender=?,biography=?,accepted=? 
	WHERE user_id=(SELECT user_id FROM users WHERE login=?)`, data.FIO, data.PhoneNumber, data.Email,
		data.Dateofb, data.Gender, data.Biography, data.Accepted, login)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`DELETE FROM languages WHERE user_id=(SELECT user_id FROM users WHERE login=?)`, login)
	if err != nil {
		return err
	}
	for _, lang := range data.Favlanguages {
		_, err = tx.Exec(`INSERT INTO languages (user_id,language) VALUES ((SELECT user_id FROM users WHERE login=?),?)
		`, login, lang)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
func GetAllUsers(db *sql.DB) ([]models.AdminView, error) {
	rows, err := db.Query(`
    SELECT u.user_id, f.user_FIO, f.email, u.login, 
           GROUP_CONCAT(l.language SEPARATOR ', ') 
    FROM users u 
    JOIN form f ON u.user_id = f.user_id
    LEFT JOIN languages l ON u.user_id = l.user_id
    GROUP BY u.user_id, f.user_FIO, f.email, u.login
    ORDER BY u.user_id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.AdminView
	for rows.Next() {
		var u models.AdminView
		var lang sql.NullString
		if err = rows.Scan(&u.UserId, &u.FIO, &u.Email, &u.Login, &lang); err != nil {
			return nil, err
		}
		if lang.Valid {
			u.Favlanguages = lang.String
		} else {
			u.Favlanguages = " "
		}
		users = append(users, u)
	}
	return users, nil
}
func GetLanguagesStat(db *sql.DB) ([]models.LangStat, error) {
	rows, err := db.Query(`SELECT language,COUNT(user_id) as cnt FROM languages 
	GROUP by language ORDER BY cnt DESC`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.LangStat
	for rows.Next() {
		var s models.LangStat
		if err := rows.Scan(&s.Name, &s.Count); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, nil
}
func DeleteUserByID(db *sql.DB, userID int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM languages WHERE user_id = ?`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM form WHERE user_id = ?`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM users WHERE user_id = ?`, userID); err != nil {
		return err
	}

	return tx.Commit()
}
func UpdateUserField(db *sql.DB, userID int, field, value string) error {

	allowedFields := map[string]string{
		"fio":       "user_FIO",
		"phone":     "phonenumb",
		"email":     "email",
		"dateofb":   "dateofb",
		"gender":    "gender",
		"biography": "biography",
		"accepted":  "accepted",
	}

	realField, ok := allowedFields[field]
	if !ok {
		return fmt.Errorf("field '%s' not allowed for update", field)
	}

	if field == "accepted" {

		accepted := 0
		if value == "on" || value == "true" || value == "1" {
			accepted = 1
		}
		_, err := db.Exec(`UPDATE form SET `+realField+` = ? WHERE user_id = ?`, accepted, userID)
		return err
	}

	if field == "dateofb" {

		if _, err := time.Parse("2006-01-02", value); err != nil {
			return fmt.Errorf("invalid date format: %s", value)
		}
	}

	_, err := db.Exec(`UPDATE form SET `+realField+` = ? WHERE user_id = ?`, value, userID)
	return err
}
