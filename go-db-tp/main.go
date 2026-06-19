package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type User struct {
	ID    int    `db:"id" gorm:"primaryKey;autoIncrement"`
	Name  string `db:"name" gorm:"not null"`
	Email string `db:"email" gorm:"unique;not null"`
}

// EXERCICE 1

func initSQLDB() *sql.DB {
	db, err := sql.Open("sqlite3", "./test.db")
	if err != nil {
		log.Fatal("Erreur de connexion SQLite (database/sql):", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("Erreur de ping SQLite (database/sql):", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL
		);
	`)
	if err != nil {
		log.Fatal("Erreur de création de table (database/sql):", err)
	}
	log.Println("✅ Base SQLite (database/sql) initialisée.")
	return db
}

func CreateUserSQL(db *sql.DB, user User) (int64, error) {
	result, err := db.Exec("INSERT INTO users (name, email) VALUES (?, ?)", user.Name, user.Email)
	if err != nil {
		return 0, fmt.Errorf("erreur insertion: %v", err)
	}
	return result.LastInsertId()
}

func GetUsersSQL(db *sql.DB) ([]User, error) {
	rows, err := db.Query("SELECT id, name, email FROM users")
	if err != nil {
		return nil, fmt.Errorf("erreur requête: %v", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, fmt.Errorf("erreur scan: %v", err)
		}
		users = append(users, u)
	}
	return users, nil
}

func GetUserByIDSQL(db *sql.DB, id int) (*User, error) {
	var u User
	err := db.QueryRow("SELECT id, name, email FROM users WHERE id = ?", id).
		Scan(&u.ID, &u.Name, &u.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Utilisateur non trouvé
		}
		return nil, fmt.Errorf("erreur requête: %v", err)
	}
	return &u, nil
}

func UpdateUserSQL(db *sql.DB, user User) error {
	_, err := db.Exec("UPDATE users SET name = ?, email = ? WHERE id = ?",
		user.Name, user.Email, user.ID)
	return err
}

func DeleteUserSQL(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

// =============================================
// EXERCICE 1.3 : Amélioration avec sqlx
// =============================================

// --- Connexion sqlx ---
func initSQLXDB() *sqlx.DB {
	db, err := sqlx.Open("sqlite3", "./test.db") // Réutilise la même base
	if err != nil {
		log.Fatal("Erreur de connexion SQLite (sqlx):", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("Erreur de ping SQLite (sqlx):", err)
	}
	log.Println("✅ Base SQLite (sqlx) initialisée.")
	return db
}

// --- Fonctions CRUD avec sqlx ---
func CreateUserSQLX(db *sqlx.DB, user User) (int64, error) {
	result, err := db.Exec("INSERT INTO users (name, email) VALUES (?, ?)", user.Name, user.Email)
	if err != nil {
		return 0, fmt.Errorf("erreur insertion: %v", err)
	}
	return result.LastInsertId()
}

func GetUsersSQLX(db *sqlx.DB) ([]User, error) {
	var users []User
	err := db.Select(&users, "SELECT id, name, email FROM users")
	return users, err
}

func GetUserByIDSQLX(db *sqlx.DB, id int) (*User, error) {
	var u User
	err := db.Get(&u, "SELECT id, name, email FROM users WHERE id = ?", id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("erreur requête: %v", err)
	}
	return &u, nil
}

func UpdateUserSQLX(db *sqlx.DB, user User) error {
	_, err := db.Exec("UPDATE users SET name = ?, email = ? WHERE id = ?",
		user.Name, user.Email, user.ID)
	return err
}

func DeleteUserSQLX(db *sqlx.DB, id int) error {
	_, err := db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

// =============================================
// EXERCICE 2 : GORM (ORM)
// =============================================

// --- 2.1. Connexion et Auto-migration ---
func initGORMDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("gorm_test.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Erreur de connexion GORM:", err)
	}
	// Auto-migration
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal("Erreur AutoMigrate GORM:", err)
	}
	log.Println("✅ Base GORM initialisée avec AutoMigrate.")
	return db
}

// --- 2.2. Fonctions CRUD avec GORM ---
func CreateUserGORM(db *gorm.DB, user User) error {
	return db.Create(&user).Error
}

func GetUsersGORM(db *gorm.DB) ([]User, error) {
	var users []User
	err := db.Find(&users).Error
	return users, err
}

func GetUserByIDGORM(db *gorm.DB, id int) (*User, error) {
	var u User
	err := db.First(&u, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func UpdateUserGORM(db *gorm.DB, user User) error {
	return db.Save(&user).Error
}

func DeleteUserGORM(db *gorm.DB, id int) error {
	return db.Delete(&User{}, id).Error
}

// =============================================
// TESTS (Exécutés dans main)
// =============================================

func testDatabaseSQL() {
	db := initSQLDB()
	defer db.Close()

	// Test Create
	user := User{Name: "Alice (SQL)", Email: "alice.sql@example.com"}
	id, err := CreateUserSQL(db, user)
	if err != nil {
		log.Println("❌ CreateUserSQL:", err)
	} else {
		log.Printf("✅ User créé avec ID: %d (database/sql)\n", id)
	}

	// Test GetAll
	users, err := GetUsersSQL(db)
	if err != nil {
		log.Println("❌ GetUsersSQL:", err)
	} else {
		log.Printf("✅ Users (database/sql): %+v\n", users)
	}

	// Test GetByID
	u, err := GetUserByIDSQL(db, int(id))
	if err != nil {
		log.Println("❌ GetUserByIDSQL:", err)
	} else {
		log.Printf("✅ User trouvé: %+v (database/sql)\n", u)
	}

	// Test Update
	u.Name = "Alice Updated (SQL)"
	if err := UpdateUserSQL(db, *u); err != nil {
		log.Println("❌ UpdateUserSQL:", err)
	} else {
		log.Println("✅ User mis à jour (database/sql)")
	}

	// Test Delete
	if err := DeleteUserSQL(db, int(id)); err != nil {
		log.Println("❌ DeleteUserSQL:", err)
	} else {
		log.Println("✅ User supprimé (database/sql)")
	}
}

func testSQLX() {
	db := initSQLXDB()
	defer db.Close()

	// Test Create
	user := User{Name: "Bob (SQLX)", Email: "bob.sqlx@example.com"}
	id, err := CreateUserSQLX(db, user)
	if err != nil {
		log.Println("❌ CreateUserSQLX:", err)
	} else {
		log.Printf("✅ User créé avec ID: %d (sqlx)\n", id)
	}

	// Test GetAll
	users, err := GetUsersSQLX(db)
	if err != nil {
		log.Println("❌ GetUsersSQLX:", err)
	} else {
		log.Printf("✅ Users (sqlx): %+v\n", users)
	}
}

func testGORM() {
	db := initGORMDB()

	// Test Create
	user := User{Name: "Charlie (GORM)", Email: "charlie.gorm@example.com"}
	if err := CreateUserGORM(db, user); err != nil {
		log.Println("❌ CreateUserGORM:", err)
	} else {
		log.Printf("✅ User créé avec ID: %d (GORM)\n", user.ID)
	}

	// Test GetAll
	users, err := GetUsersGORM(db)
	if err != nil {
		log.Println("❌ GetUsersGORM:", err)
	} else {
		log.Printf("✅ Users (GORM): %+v\n", users)
	}

	// Test GetByID
	u, err := GetUserByIDGORM(db, user.ID)
	if err != nil {
		log.Println("❌ GetUserByIDGORM:", err)
	} else {
		log.Printf("✅ User trouvé: %+v (GORM)\n", u)
	}

	// Test Update
	u.Name = "Charlie Updated (GORM)"
	if err := UpdateUserGORM(db, *u); err != nil {
		log.Println("❌ UpdateUserGORM:", err)
	} else {
		log.Println("✅ User mis à jour (GORM)")
	}

	// Test Delete
	if err := DeleteUserGORM(db, u.ID); err != nil {
		log.Println("❌ DeleteUserGORM:", err)
	} else {
		log.Println("✅ User supprimé (GORM)")
	}
}

func main() {
	// --- Exercice 1: database/sql ---
	log.Println("\n=== TESTS database/sql ===")
	testDatabaseSQL()

	// --- Exercice 1.3: sqlx ---
	log.Println("\n=== TESTS sqlx ===")
	testSQLX()

	// --- Exercice 2: GORM ---
	log.Println("\n=== TESTS GORM ===")
	testGORM()
}
