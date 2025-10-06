package handlers

import (
    "database/sql"
    "log"
    "net/http"
    "strconv"
    "time"

    "todo-backend/models"  

    "github.com/gin-gonic/gin"
)

type TodoHandler struct {
    DB *sql.DB
}

// GET /api/todos – Liste toutes les tâches
func (h *TodoHandler) GetTodos(c *gin.Context) {
    rows, err := h.DB.Query("SELECT id, title, completed, created_at, updated_at FROM todos ORDER BY created_at DESC")
    if err != nil {
        log.Println("Erreur GET todos : ", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Échec récupération tâches"})
        return
    }
    defer rows.Close()

    // Fix Corrigé : Initialisez comme slice vide (évite "null" si DB vide)
    todos := []models.Todo{}
    for rows.Next() {
        var todo models.Todo
        if err := rows.Scan(&todo.ID, &todo.Title, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt); err != nil {
            log.Println("Erreur scan todo : ", err)
            continue
        }
        todos = append(todos, todo)
    }

    // Amélioration : Vérifiez erreurs après scan (ex. : DB partial fail)
    if err := rows.Err(); err != nil {
        log.Println("Erreur rows après scan : ", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du scan des tâches"})
        return
    }

    c.JSON(http.StatusOK, todos)  // Maintenant : [] si vide, ou [{"id":1,...}]
}

// POST /api/todos – Crée une nouvelle tâche
func (h *TodoHandler) CreateTodo(c *gin.Context) {
    // Debug: Log de la requête reçue
    log.Printf("=== CreateTodo Debug ===")
    log.Printf("Content-Type: %s", c.GetHeader("Content-Type"))
    log.Printf("Method: %s", c.Request.Method)
    
    var input models.Todo
    if err := c.ShouldBindJSON(&input); err != nil {
        log.Printf("Erreur binding JSON : %v", err)
        log.Printf("Input reçu: %+v", input)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides", "details": err.Error()})
        return
    }
    
    log.Printf("Input valide reçu: %+v", input)

    // Validation : Title requis et non vide
    if input.Title == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Titre requis"})
        return
    }

    // Utilisez input.Completed (default false si non fourni)
    completed := input.Completed  // Respecte le JSON envoyé

    now := time.Now()
    var id int
    err := h.DB.QueryRow(
        "INSERT INTO todos (title, completed, created_at, updated_at) VALUES ($1, $2, $3, $4) RETURNING id",
        input.Title, completed, now, now,  // $1=title, $2=completed, $3=created_at, $4=updated_at
    ).Scan(&id)
    if err != nil {
        log.Println("Erreur création todo : ", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Échec création tâche"})
        return
    }

    // Amélioration : Retournez le todo complet (avec ID généré)
    createdTodo := models.Todo{
        ID:        id,
        Title:     input.Title,
        Completed: completed,
        CreatedAt: now,
        UpdatedAt: now,
    }
    c.JSON(http.StatusCreated, createdTodo)  // Retourne {"id":1, "title":"...", "completed":false, ...}
}

// PUT /api/todos/:id – Met à jour une tâche
func (h *TodoHandler) UpdateTodo(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ID invalide"})
        return
    }

    var input models.Todo
    if err := c.ShouldBindJSON(&input); err != nil {
        log.Println("Erreur binding JSON update : ", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
        return
    }

    now := time.Now()
    result, err := h.DB.Exec(
        "UPDATE todos SET title = $1, completed = $2, updated_at = $3 WHERE id = $4",
        input.Title, input.Completed, now, id,
    )
    if err != nil {
        log.Println("Erreur update todo : ", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Échec mise à jour"})
        return
    }

    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": "Tâche non trouvée"})
        return
    }

    // Amélioration : Ajoutez ID dans réponse
    c.JSON(http.StatusOK, gin.H{"id": id, "message": "Tâche mise à jour !"})
}

// DELETE /api/todos/:id – Supprime une tâche
func (h *TodoHandler) DeleteTodo(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ID invalide"})
        return
    }

    result, err := h.DB.Exec("DELETE FROM todos WHERE id = $1", id)
    if err != nil {
        log.Println("Erreur delete todo : ", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Échec suppression"})
        return
    }

    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": "Tâche non trouvée"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Tâche supprimée !"})
}