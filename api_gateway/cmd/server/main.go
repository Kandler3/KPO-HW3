package main

import (
	analisyspb "analisysservice/pkg/api"
	"apigateway/internal/client"
	"apigateway/internal/config"
	"apigateway/internal/handler"
	"apigateway/internal/middleware"
	"common_library/logging"
	"context"
	filepb "fileservice/pkg/api"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

func main() {
	ctx := context.Background()
	zapLogger, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}

	logger := logging.New(zapLogger)

	cfg, err := config.New()
	if err != nil {
		logger.Fatal(ctx, "cannot create config", zap.Error(err))
	}

	fileGrpcClient, fileCloseFunc := client.New(ctx, cfg.FileServiceURL)
	defer fileCloseFunc()

	fileClient := filepb.NewFileServiceClient(fileGrpcClient)
	fileHandler := handler.NewFileHandler(fileClient, cfg.MinioURL)

	analisysGrpcClient, analisysCloseFunc := client.New(ctx, cfg.AnalisysServiceURL)
	defer analisysCloseFunc()

	analisysClient := analisyspb.NewAnalisysServiceClient(analisysGrpcClient)
	analisysHandler := handler.NewAnalisysHandler(analisysClient, fileClient)

	r := chi.NewRouter()
	r.Use(middleware.NewLoggingMiddleware(logger))
	
	r.Route("/files", func(r chi.Router) {
		fileHandler.RegisterRoutes(r)
	})

	r.Route("/analisys", func(r chi.Router) {
		analisysHandler.RegisterRoutes(r)
	})

	port := fmt.Sprintf(":%d", cfg.HTTPPort)
	logger.Info(ctx, "Starting server", zap.String("port", port))

	err = http.ListenAndServe(port, r)
	if err != nil {
		logger.Fatal(ctx, "cannot start http server", zap.Error(err))
	}
}
