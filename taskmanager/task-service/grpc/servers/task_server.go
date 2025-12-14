package servers

import (
	"context"

	pb "task-service/grpc/pb"
	"task-service/models"
	"task-service/services"
)

type TaskGRPCServer struct {
	pb.UnimplementedTaskServiceServer
	taskService *services.TaskService
}

func NewTaskGRPCServer(taskService *services.TaskService) *TaskGRPCServer {
	return &TaskGRPCServer{
		taskService: taskService,
	}
}

func (s *TaskGRPCServer) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.TaskResponse, error) {
	task := &models.Task{
		Title:       req.Title,
		Description: req.Description,
		UserID:      uint(req.UserId),
		Status:      "pending",
	}

	err := s.taskService.CreateTask(task)
	if err != nil {
		return nil, err
	}

	return &pb.TaskResponse{
		Task: &pb.Task{
			Id:          int64(task.ID),
			Title:       task.Title,
			Description: task.Description,
			Status:      task.Status,
			UserId:      int64(task.UserID),
		},
	}, nil
}

func (s *TaskGRPCServer) GetTask(ctx context.Context, req *pb.GetTaskRequest) (*pb.TaskResponse, error) {
	task, err := s.taskService.GetTask(uint(req.Id), uint(req.UserId))
	if err != nil {
		return nil, err
	}

	return &pb.TaskResponse{
		Task: &pb.Task{
			Id:          int64(task.ID),
			Title:       task.Title,
			Description: task.Description,
			Status:      task.Status,
			UserId:      int64(task.UserID),
		},
	}, nil
}

func (s *TaskGRPCServer) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksResponse, error) {
	tasks, err := s.taskService.GetAllTasksByUser(uint(req.UserId))
	if err != nil {
		return nil, err
	}

	pbTasks := make([]*pb.Task, len(tasks))
	for i, task := range tasks {
		pbTasks[i] = &pb.Task{
			Id:          int64(task.ID),
			Title:       task.Title,
			Description: task.Description,
			Status:      task.Status,
			UserId:      int64(task.UserID),
		}
	}

	return &pb.ListTasksResponse{Tasks: pbTasks}, nil
}
