package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func initDB() {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "/app/data/content.db"
	}
	os.MkdirAll(filepath.Dir(dbPath), 0755)

	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		panic(err)
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS clients (
		id TEXT PRIMARY KEY, name TEXT NOT NULL, niche TEXT, tone TEXT, platforms TEXT, created_at TEXT
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS content (
		id TEXT PRIMARY KEY, client_id TEXT, type TEXT, platform TEXT, caption TEXT,
		hashtags TEXT, scheduled_date TEXT, status TEXT DEFAULT 'draft', created_at TEXT
	)`)
}

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func root(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"service": "Content Packages API", "version": "1.0.0"})
}

type ClientReq struct {
	Name      string   `json:"name" binding:"required"`
	Niche     string   `json:"niche"`
	Tone      string   `json:"tone"`
	Platforms []string `json:"platforms"`
}

func addClient(c *gin.Context) {
	var req ClientReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cid := uuid.New().String()
	platforms := ""
	for i, p := range req.Platforms {
		if i > 0 {
			platforms += ","
		}
		platforms += p
	}

	_, err := db.Exec("INSERT INTO clients (id, name, niche, tone, platforms, created_at) VALUES (?,?,?,?,?,?)",
		cid, req.Name, req.Niche, req.Tone, platforms, time.Now().Format(time.RFC3339))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"client_id": cid, "message": fmt.Sprintf("Client %s created", req.Name)})
}

func listClients(c *gin.Context) {
	rows, err := db.Query("SELECT * FROM clients ORDER BY created_at DESC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var clients []gin.H
	for rows.Next() {
		var id, name, niche, tone, platforms, createdAt string
		rows.Scan(&id, &name, &niche, &tone, &platforms, &createdAt)
		clients = append(clients, gin.H{
			"id": id, "name": name, "niche": niche, "tone": tone, "platforms": platforms, "created_at": createdAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"clients": clients})
}

type GenReq struct {
	ClientID     string `json:"client_id" binding:"required"`
	Month        string `json:"month"`
	PostsPerWeek int    `json:"posts_per_week"`
}

func generate(c *gin.Context) {
	var req GenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var id, name, niche, tone, platforms, createdAt string
	err := db.QueryRow("SELECT * FROM clients WHERE id=?", req.ClientID).Scan(&id, &name, &niche, &tone, &platforms, &createdAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Client not found"})
		return
	}

	month := req.Month
	if month == "" {
		month = time.Now().Format("2006-01")
	}

	platformList := []string{"instagram", "twitter"}
	if platforms != "" {
		platformList = splitPlatforms(platforms)
	}

	captions := []string{
		"Ready to elevate your {niche} game? Here's our top tip of the week.",
		"Behind the scenes: how we help {niche} businesses grow every day.",
		"3 things every {niche} business needs to know this month.",
		"Case study: How one client doubled their results in 30 days.",
		"Your weekly {niche} insight — what's working right now.",
	}

	count := 0
	for i := range req.PostsPerWeek * 4 {
		for _, plat := range platformList {
			caption := captions[i%len(captions)]
			hashtags := fmt.Sprintf("#%s #%s #business #tips #growth", niche, plat)
			day := i/len(platformList) + 1
			sched := fmt.Sprintf("%s-%02d", month, day)
			cid := uuid.New().String()

			_, err := db.Exec("INSERT INTO content (id, client_id, type, platform, caption, hashtags, scheduled_date, status, created_at) VALUES (?,?,?,?,?,?,?,?,?)",
				cid, req.ClientID, "carousel", plat, caption, hashtags, sched, "scheduled", time.Now().Format(time.RFC3339))
			if err != nil {
				continue
			}
			count++
		}
	}

	c.JSON(http.StatusOK, gin.H{"generated": count, "client": name, "month": month})
}

func getCalendar(c *gin.Context) {
	clientID := c.Param("cid")
	month := c.Query("month")

	var rows *sql.Rows
	var err error
	if month != "" {
		rows, err = db.Query("SELECT * FROM content WHERE client_id=? AND scheduled_date LIKE ? ORDER BY scheduled_date", clientID, month+"%")
	} else {
		rows, err = db.Query("SELECT * FROM content WHERE client_id=? ORDER BY scheduled_date", clientID)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var items []gin.H
	for rows.Next() {
		var id, clientID, typ, platform, caption, hashtags, scheduledDate, status, createdAt string
		rows.Scan(&id, &clientID, &typ, &platform, &caption, &hashtags, &scheduledDate, &status, &createdAt)
		items = append(items, gin.H{
			"id": id, "client_id": clientID, "type": typ, "platform": platform,
			"caption": caption, "hashtags": hashtags, "scheduled_date": scheduledDate,
			"status": status, "created_at": createdAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"calendar": items, "total": len(items)})
}

func splitPlatforms(s string) []string {
	var result []string
	current := ""
	for _, c := range s {
		if c == ',' {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func main() {
	initDB()
	defer db.Close()

	r := gin.Default()
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "*")
		c.Header("Access-Control-Allow-Headers", "*")
		c.Next()
	})

	r.GET("/health", health)
	r.GET("/", root)
	r.POST("/clients", addClient)
	r.GET("/clients", listClients)
	r.POST("/clients/:cid/generate", generate)
	r.GET("/clients/:cid/calendar", getCalendar)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	r.Run(":" + port)
}
