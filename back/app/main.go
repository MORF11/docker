package main

import (
	"database/sql"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

var db *sql.DB

func main() {
	dsn := "host=localhost port=5432 user=postgres dbname="+os.Getenv("DB_NAME")+" sslmode=disable"

	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		panic(err)
	}

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		if err := db.Ping(); err != nil {
			c.JSON(http.StatusOK, gin.H{"status": "degraded", "db": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "db": "ok"})
	})

	r.GET("/items", func(c *gin.Context) {
		rows, err := db.Query("SELECT id, name, created_at FROM items ORDER BY id")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		items := []gin.H{}
		for rows.Next() {
			var id int
			var name string
			var createdAt any
			if err := rows.Scan(&id, &name, &createdAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			items = append(items, gin.H{"id": id, "name": name, "created_at": createdAt})
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	})

	r.POST("/items", func(c *gin.Context) {
		var body struct {
			Name string `form:"name" json:"name" binding:"required"`
		}
		if err := c.ShouldBind(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var id int
		var createdAt any
		err := db.QueryRow(
			"INSERT INTO items (name) VALUES ($1) RETURNING id, created_at",
			body.Name,
		).Scan(&id, &createdAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"id": id, "name": body.Name, "created_at": createdAt})
	})

	r.Run("0.0.0.0:8000")
}
