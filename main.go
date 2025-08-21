package main

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

type Tarea struct {
	Id       string `json:"id"`
	Titulo   string `json:"titulo"`
	Completa bool   `json:"completa"`
}

type Customer struct {
	Id    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var db *sql.DB

func main() {
	var err error
	connStr := "user=postgres password=MiRo220985330 dbname=customerdb host=localhost port=5433 sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("¡Conexión a PostgreSQL exitosa!")

	// Crea la tabla si no existe
	// _, err = db.Exec("CREATE TABLE IF NOT EXISTS users (id SERIAL PRIMARY KEY, name TEXT)")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println("Conexión y tabla de clientes lista.")

	r := gin.Default()
	r.POST("/customers", save)
	r.GET("/customers", getAll)
	r.GET("/customers/:id", getById)
	r.Run(":8080")
	return

	var tareas = []Tarea{{Titulo: "1", Id: "1", Completa: false}, {Titulo: "2", Id: "2", Completa: false}, {Titulo: "3", Id: "3", Completa: true}, {Titulo: "4", Id: "4", Completa: false}, {Titulo: "5", Id: "5", Completa: false}}

	// Inicializa el router (motor de Gin)
	// r := gin.Default()

	r.POST("/tareas", func(c *gin.Context) {
		var taskk Tarea

		if err := c.BindJSON(&taskk); err != nil {
			return
		}
		tareas = append(tareas, taskk)

		c.JSON(200, taskk)
	})

	r.GET("/tareas", func(c *gin.Context) {
		// Envía una respuesta JSON
		c.JSON(200, gin.H{
			"mensaje": "¡pong!",
		})
	})

	r.GET("/tareas/:id", func(c *gin.Context) {
		// Envía una respuesta JSON
		// Búsqueda simple en el slice
		id := c.Param("id")
		var encontrada *Tarea
		for i := range tareas {
			if tareas[i].Id == id {
				encontrada = &tareas[i]
				break
			}
		}

		if encontrada != nil {
			fmt.Println("Encontrada:", encontrada.Titulo, "- Completa:", encontrada.Completa)
			c.JSON(200, encontrada)
		} else {
			c.JSON(404, gin.H{
				"mensaje": "not found",
			})
			fmt.Println("No se encontró la tarea con Id", id)
		}
	})

	// Define una ruta para la URL /ping
	r.GET("/ping", func(c *gin.Context) {
		// Envía una respuesta JSON
		c.JSON(200, gin.H{
			"mensaje": "¡pong!",
		})
	})

	// Inicia el servidor en el puerto 8080
	r.Run(":8080")
}

func save(c *gin.Context) {
	var ctmer Customer
	if err := c.BindJSON(&ctmer); err != nil {
		c.JSON(400, gin.H{"error": "JSON no válido"})
		return
	}

	sqlStatement := `INSERT INTO customer (name,email) VALUES ($1,$2) RETURNING id`
	err := db.QueryRow(sqlStatement, ctmer.Name, ctmer.Email).Scan(&ctmer.Id)
	if err != nil {
		c.JSON(500, gin.H{"error": "Error al crear cliente"})
		return
	}
	c.JSON(201, ctmer)
}

func getAll(c *gin.Context) {
	rows, err := db.Query("SELECT id, name FROM customer")
	if err != nil {
		c.JSON(500, gin.H{"error": "Error al obtener clientes"})
		return
	}
	defer rows.Close()

	var customers []Customer
	for rows.Next() {
		var found Customer
		if err := rows.Scan(&found.Id, &found.Name); err != nil {
			log.Println("Error en el escaneo:", err)
			continue
		}
		customers = append(customers, found)
	}
	c.JSON(200, customers)
}

func getById(c *gin.Context) {
	var found Customer

	id, errConv := strconv.Atoi(c.Param("id"))
	if errConv != nil {
		c.JSON(400, gin.H{"error": "ID inválido"})
		return
	}
	err := db.QueryRow("SELECT id, name, email FROM customer where id=$1;", id).
		Scan(&found.Id, &found.Name, &found.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "Cliente no encontrado"})
		} else {
			log.Println("Error en la consulta:", err)
			c.JSON(500, gin.H{"error": "Error al obtener cliente"})
		}
		return
	}
	c.JSON(200, found)
}
