package main

/*
Hecho por:
Eduardo Miranda 32282061
Victor Zanotti 32590865
*/
import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	tasksFileName    = "tasks.json"
	statusNew        = "New"
	statusInProgress = "in-progress"
	statusDone       = "done"
)

type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func getTasksFilePath() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("no se pudo obtener el directorio actual: %w", err)
	}
	return filepath.Join(cwd, tasksFileName), nil
}

func ensureTasksFile(filePath string) error {
	_, err := os.Stat(filePath)
	if errors.Is(err, os.ErrNotExist) {
		return os.WriteFile(filePath, []byte("[]\n"), 0o644)
	}
	if err != nil {
		return fmt.Errorf("no se pudo acceder a %s: %w", tasksFileName, err)
	}
	return nil
}

func loadTasks() ([]Task, string, error) {
	filePath, err := getTasksFilePath()
	if err != nil {
		return nil, "", err
	}
	if err := ensureTasksFile(filePath); err != nil {
		return nil, "", err
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, "", fmt.Errorf("no se pudo leer %s: %w", tasksFileName, err)
	}

	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return []Task{}, filePath, nil
	}

	var tasks []Task
	if err := json.Unmarshal([]byte(trimmed), &tasks); err != nil {
		return nil, "", fmt.Errorf("el archivo %s está corrupto o no contiene un arreglo JSON válido: %w", tasksFileName, err)
	}
	if tasks == nil {
		return nil, "", fmt.Errorf("el contenido de %s debe ser un arreglo JSON ([...])", tasksFileName)
	}

	return tasks, filePath, nil
}

func saveTasks(filePath string, tasks []Task) error {
	if err := ensureTasksFile(filePath); err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("no se pudieron serializar las tareas a JSON: %w", err)
	}
	encoded = append(encoded, '\n')
	if err := os.WriteFile(filePath, encoded, 0o644); err != nil {
		return fmt.Errorf("no se pudo guardar %s: %w", tasksFileName, err)
	}
	return nil
}

func getNextID(tasks []Task) int {
	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	return maxID + 1
}

func parseTaskID(rawID string, exists bool, action string) (int, error) {
	if !exists || strings.TrimSpace(rawID) == "" {
		return 0, fmt.Errorf("falta el ID para '%s'. Debe ser un número entero positivo", action)
	}
	id, err := strconv.Atoi(rawID)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("ID inválido '%s' para '%s'. Debe ser un número entero positivo", rawID, action)
	}
	return id, nil
}

func requireDescription(rawDesc string, exists bool, action string) (string, error) {
	if !exists || strings.TrimSpace(rawDesc) == "" {
		return "", fmt.Errorf("falta la descripción para '%s'. Proporciona un texto no vacío", action)
	}
	return strings.TrimSpace(rawDesc), nil
}

func findTaskIndex(tasks []Task, id int) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func formatTask(t Task) string {
	return fmt.Sprintf("[#%d] (%s) %s | Actualizada: %s", t.ID, t.Status, t.Description, t.UpdatedAt)
}

func printTasks(tasks []Task, emptyMsg string) {
	if len(tasks) == 0 {
		fmt.Println(emptyMsg)
		return
	}
	for _, t := range tasks {
		fmt.Println(formatTask(t))
	}
}

func isValidStatus(status string) bool {
	return status == statusNew || status == statusInProgress || status == statusDone
}

func printUsage() {
	fmt.Println(`Uso: task-tracker <comando> [argumentos...]

Comandos disponibles:
  add "<descripción>"                  Agrega una nueva tarea
  update <id> "<nueva descripción>"    Actualiza la descripción de una tarea
  delete <id>                          Elimina una tarea
  in-progress <id>                     Marca una tarea como en curso
  done <id>                       	   Marca una tarea como realizada
  list                                 Lista todas las tareas
  list done                            Lista las tareas realizadas
  list new                             Lista las tareas no realizadas
  list in-progress                     Lista las tareas en curso
  help                                 Muestra esta ayuda`)
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		printUsage()
		return nil
	}

	command := args[0]
	now := time.Now().Format("2006-01-02 15:04")

	switch command {
	case "add":
		desc, err := requireDescription(safeArg(args, 1), len(args) > 1, "add")
		if err != nil {
			return err
		}
		tasks, filePath, err := loadTasks()
		if err != nil {
			return err
		}
		newTask := Task{
			ID:          getNextID(tasks),
			Description: desc,
			Status:      statusNew,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		tasks = append(tasks, newTask)
		if err := saveTasks(filePath, tasks); err != nil {
			return err
		}
		fmt.Printf("Tarea agregada correctamente (ID: %d).\n", newTask.ID)

	case "update":
		id, err := parseTaskID(safeArg(args, 1), len(args) > 1, "update")
		if err != nil {
			return err
		}
		desc, err := requireDescription(safeArg(args, 2), len(args) > 2, "update")
		if err != nil {
			return err
		}
		tasks, filePath, err := loadTasks()
		if err != nil {
			return err
		}
		idx := findTaskIndex(tasks, id)
		if idx == -1 {
			return fmt.Errorf("no se encontró ninguna tarea con el ID %d", id)
		}
		tasks[idx].Description = desc
		tasks[idx].UpdatedAt = now
		if err := saveTasks(filePath, tasks); err != nil {
			return err
		}
		fmt.Printf("Tarea %d actualizada correctamente.\n", id)

	case "delete":
		id, err := parseTaskID(safeArg(args, 1), len(args) > 1, "delete")
		if err != nil {
			return err
		}
		tasks, filePath, err := loadTasks()
		if err != nil {
			return err
		}
		idx := findTaskIndex(tasks, id)
		if idx == -1 {
			return fmt.Errorf("no se encontró ninguna tarea con el ID %d", id)
		}
		tasks = append(tasks[:idx], tasks[idx+1:]...)
		if err := saveTasks(filePath, tasks); err != nil {
			return err
		}
		fmt.Printf("Tarea %d eliminada correctamente.\n", id)

	case "in-progress":
		id, err := parseTaskID(safeArg(args, 1), len(args) > 1, "in-progress")
		if err != nil {
			return err
		}
		tasks, filePath, err := loadTasks()
		if err != nil {
			return err
		}
		idx := findTaskIndex(tasks, id)
		if idx == -1 {
			return fmt.Errorf("no se encontró ninguna tarea con el ID %d", id)
		}
		tasks[idx].Status = statusInProgress
		tasks[idx].UpdatedAt = now
		if err := saveTasks(filePath, tasks); err != nil {
			return err
		}
		fmt.Printf("Tarea %d marcada como en curso (%s).\n", id, statusInProgress)

	case "done":
		id, err := parseTaskID(safeArg(args, 1), len(args) > 1, "done")
		if err != nil {
			return err
		}
		tasks, filePath, err := loadTasks()
		if err != nil {
			return err
		}
		idx := findTaskIndex(tasks, id)
		if idx == -1 {
			return fmt.Errorf("no se encontró ninguna tarea con el ID %d", id)
		}
		tasks[idx].Status = statusDone
		tasks[idx].UpdatedAt = now
		if err := saveTasks(filePath, tasks); err != nil {
			return err
		}
		fmt.Printf("Tarea %d marcada como realizada (%s).\n", id, statusDone)

	case "list":
		tasks, _, err := loadTasks()
		if err != nil {
			return err
		}
		if len(args) == 1 {
			printTasks(tasks, "No hay tareas registradas.")
			return nil
		}
		filter := args[1]
		if !isValidStatus(filter) {
			return fmt.Errorf("filtro desconocido '%s'. Usa: %s, %s o %s", filter, statusDone, statusNew, statusInProgress)
		}
		var filtered []Task
		for _, t := range tasks {
			if t.Status == filter {
				filtered = append(filtered, t)
			}
		}
		printTasks(filtered, fmt.Sprintf("No hay tareas con estado '%s'.", filter))

	default:
		return fmt.Errorf("comando desconocido '%s'. Ejecuta 'help' para ver los comandos válidos", command)
	}

	return nil
}

func safeArg(args []string, index int) string {
	if index >= 0 && index < len(args) {
		return args[index]
	}
	return ""
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
