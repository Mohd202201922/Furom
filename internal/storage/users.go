package storage

import (
	"database/sql"
	"fmt"
	"forum/internal/models"
	"log"
	"time"
)

func InsertUser(userId, userName, email, password string) error {

	insertUser, err := models.DB.Prepare("INSERT INTO users ( UserID , UserName, Email, Password, createdAt ) values (?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	currentTime := time.Now()
	_, err = insertUser.Exec(userId, userName, email, password, currentTime)
	if err != nil {
		log.Printf("Unable to isert new user : %v", err)
		return err
	}

	models.CurrentUser = models.User{UserID: userId, UserName: userName, Email: email, Password: password}
	models.CurrentUser.CreatedAt = currentTime.Format("2006-01-02 15:04:05")
	fmt.Println("New User Inserted Successfully!")

	return nil

}

func BringUser(email, password string, u *models.User) error {

	row := models.DB.QueryRow("SELECT UserID, UserName, Email, Password, createdAt FROM users WHERE email = ? AND password = ?", email, password)

	err := row.Scan(&u.UserID, &u.UserName, &u.Email, &u.Password, &u.CreatedAt)

	if err == sql.ErrNoRows {
		return err
	}

	if err != nil {
		return err
	}

	return nil
}

func GetUserByUUID(uuid string) (*models.User, error) {
	u := &models.User{}
	row := models.DB.QueryRow("SELECT UserID , UserName, Email, Password, createdAt FROM users WHERE userId = ?", uuid)

	err := row.Scan(&u.UserID, &u.UserName, &u.Email, &u.Password, &u.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	u.CreatedAt = convertTime(u.CreatedAt)

	return u, nil
}

// func fetchUsers() {
// 	rows, _ := models.DB.Query("select * from users")
// 	for rows.Next() {
// 		n := new(User)
// 		rows.Scan(&n.UserID, &n.UserName, &n.Email, &n.Password, &n.CreatedAt)
// 		n.CreatedAt = convertTime(n.CreatedAt)
// 		// fmt.Println(n.UserID, n.UserName, n.Email, n.Password, n.CreatedAt, "\n")
// 	}
// }
