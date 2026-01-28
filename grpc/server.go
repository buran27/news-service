package grpc

import (
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"  // gRPC
	"news-service/db"         // Наша БД
	"news-service/proto"      // Сгенерированный protobuf
)

type server struct {
	proto.UnimplementedNewsServiceServer  // Для совместимости
}

// GetNews реализует RPC-метод
func (s *server) GetNews(ctx context.Context, req *proto.GetNewsRequest) (*proto.GetNewsResponse, error) {
	limit := req.Limit
	if limit == 0 {
		limit = 10  // Дефолт
	}

	rows, err := db.DB.Query("SELECT title, summary, url FROM news ORDER BY created_at DESC LIMIT $1", limit)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса БД: %v", err)
	}
	defer rows.Close()

	resp := &proto.GetNewsResponse{}
	for rows.Next() {
		var title, summary, url string
		rows.Scan(&title, &summary, &url)
		resp.News = append(resp.News, &proto.NewsItem{Title: title, Summary: summary, Url: url})
	}
	return resp, nil
}

// StartGRPCServer запускает gRPC-сервер
func StartGRPCServer() {
	lis, err := net.Listen("tcp", ":50051")  // Порт
	if err != nil {
		log.Fatalf("ошибка прослушки: %v", err)
	}
	s := grpc.NewServer()
	proto.RegisterNewsServiceServer(s, &server{})
	log.Println("gRPC сервер запущен на :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("ошибка сервера: %v", err)
	}
}