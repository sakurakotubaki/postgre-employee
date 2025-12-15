package main

import (
	"context"
	"employee-app/ent"
	"employee-app/handlers"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"

	_ "github.com/lib/pq"
)

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	// DB接続文字列を環境変数から構築
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "test")
	dbPassword := getEnv("DB_PASSWORD", "test")
	dbName := getEnv("DB_NAME", "test")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	// DB接続
	client, err := ent.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("データベース接続エラー: %v", err)
	}
	defer client.Close()

	// マイグレーション実行
	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("スキーマ作成エラー: %v", err)
	}

	app := fiber.New(fiber.Config{
		Views: handlers.NewTemplateEngine(),
	})

	app.Use(logger.New())

	// 静的ファイル
	app.Static("/static", "./static")

	// ハンドラー初期化
	h := handlers.NewHandler(client)

	// ルーティング
	app.Get("/", h.Index)

	// 会社
	app.Get("/companies", h.ListCompanies)
	app.Get("/companies/new", h.NewCompanyForm)
	app.Post("/companies", h.CreateCompany)
	app.Get("/companies/:id/edit", h.EditCompanyForm)
	app.Put("/companies/:id", h.UpdateCompany)
	app.Delete("/companies/:id", h.DeleteCompany)

	// 部門
	app.Get("/departments", h.ListDepartments)
	app.Get("/departments/new", h.NewDepartmentForm)
	app.Post("/departments", h.CreateDepartment)
	app.Get("/departments/:id/edit", h.EditDepartmentForm)
	app.Put("/departments/:id", h.UpdateDepartment)
	app.Delete("/departments/:id", h.DeleteDepartment)

	// 社員
	app.Get("/employees", h.ListEmployees)
	app.Get("/employees/new", h.NewEmployeeForm)
	app.Post("/employees", h.CreateEmployee)
	app.Get("/employees/:id/edit", h.EditEmployeeForm)
	app.Put("/employees/:id", h.UpdateEmployee)
	app.Delete("/employees/:id", h.DeleteEmployee)

	port := getEnv("PORT", "3001")
	log.Printf("サーバー起動: http://localhost:%s", port)
	log.Fatal(app.Listen(":" + port))
}
