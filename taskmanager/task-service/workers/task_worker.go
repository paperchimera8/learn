package workers

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"task-service/grpc/servers"
	"task-service/models"
	"task-service/services"
)

type TaskWorker struct {
	taskService *services.TaskService
	notifClient *servers.NotificationClient
	workerCount int
}

func NewTaskWorker(taskService *services.TaskService, notifClient *servers.NotificationClient, workerCount int) *TaskWorker {
	return &TaskWorker{
		taskService: taskService,
		notifClient: notifClient,
		workerCount: workerCount,
	}
}

func (tw *TaskWorker) Start() {
	taskChan := make(chan *models.Task)
	var wg sync.WaitGroup

	// Запускаем воркеры
	for i := 1; i <= tw.workerCount; i++ {
		wg.Add(1)
		go tw.worker(i, taskChan, &wg)
	}

	// Запускаем генератор задач из БД
	go tw.fetchTasksFromDB(taskChan)

	wg.Wait()
}

func (tw *TaskWorker) worker(id int, tasks <-chan *models.Task, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		fmt.Printf("Воркер %d начал обработку задачи #%d: %s\n", id, task.ID, task.Title)

		// Симуляция обработки задачи
		time.Sleep(time.Duration(500+id*100) * time.Millisecond)

		// Обновляем статус задачи в БД
		task.Status = "completed"
		err := tw.taskService.UpdateTask(task.ID, task.UserID, task)

		if err != nil {
			fmt.Printf("Ошибка обновления задачи #%d: %v\n", task.ID, err)
		} else {
			fmt.Printf("Воркер %d завершил задачу #%d\n", id, task.ID)

			// Отправляем уведомление через gRPC -> Notification Service
			if tw.notifClient != nil {
				err := tw.notifClient.SendTaskUpdate(
					strconv.FormatUint(uint64(task.UserID), 10),
					int(task.ID),
					"completed",
					100,
				)
				if err != nil {
					fmt.Printf("⚠️  Не удалось отправить уведомление: %v\n", err)
				}
			}
		}
	}
}

func (tw *TaskWorker) fetchTasksFromDB(taskChan chan<- *models.Task) {
	// Бесконечный цикл проверки новых задач
	ticker := time.NewTicker(2 * time.Second) // Проверяем каждые 2 секунды
	defer ticker.Stop()

	for {
		// Получаем pending задачи из БД
		tasks, err := tw.taskService.GetPendingTasks()
		if err != nil {
			fmt.Printf("Ошибка получения задач: %v\n", err)
			time.Sleep(5 * time.Second)
			continue
		}

		if len(tasks) > 0 {
			fmt.Printf("Найдено %d pending задач для обработки\n", len(tasks))
			for i := range tasks {
				taskChan <- &tasks[i]
			}
		}

		// Ждем следующего тика
		<-ticker.C
	}
}

// StartBackground запускает воркеры в фоновом режиме
func (tw *TaskWorker) StartBackground() {
	go func() {
		fmt.Println("Воркеры запущены в фоновом режиме")
		tw.Start()
	}()
}
