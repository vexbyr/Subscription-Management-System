package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"subscription-management-system/database"
	"subscription-management-system/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB() {
	dsn := "host=localhost user=postgres password=Vexbyr2025_ dbname=subscription_management_test port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect to test database")
	}
	db.AutoMigrate(&models.User{}, &models.Plan{}, &models.Subscription{}, &models.Billing{})

	// Очищаем таблицы перед каждым тестом
	db.Exec("TRUNCATE TABLE billings, subscriptions, users, plans RESTART IDENTITY CASCADE")

	database.DB = db
}
func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	return r
}

// Тест 1: Успешная регистрация
func TestRegister_Success(t *testing.T) {
	setupTestDB()
	r := setupRouter()
	r.POST("/auth/register", Register)

	body := map[string]string{
		"name":     "Алибек",
		"email":    "alibek@mail.com",
		"password": "123456",
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

// Тест 2: Регистрация без email
func TestRegister_MissingEmail(t *testing.T) {
	setupTestDB()
	r := setupRouter()
	r.POST("/auth/register", Register)

	body := map[string]string{
		"name":     "Алибек",
		"password": "123456",
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// Тест 3: Успешный логин
func TestLogin_Success(t *testing.T) {
	setupTestDB()
	r := setupRouter()
	r.POST("/auth/register", Register)
	r.POST("/auth/login", Login)

	// Сначала регистрируем
	regBody := map[string]string{
		"name":     "Алибек",
		"email":    "alibek@mail.com",
		"password": "123456",
	}
	jsonBody, _ := json.Marshal(regBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	// Потом логинимся
	loginBody := map[string]string{
		"email":    "alibek@mail.com",
		"password": "123456",
	}
	jsonBody, _ = json.Marshal(loginBody)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// Тест 4: Логин с неверным паролем
func TestLogin_WrongPassword(t *testing.T) {
	setupTestDB()
	r := setupRouter()
	r.POST("/auth/register", Register)
	r.POST("/auth/login", Login)

	regBody := map[string]string{
		"name":     "Алибек",
		"email":    "alibek@mail.com",
		"password": "123456",
	}
	jsonBody, _ := json.Marshal(regBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	loginBody := map[string]string{
		"email":    "alibek@mail.com",
		"password": "wrongpassword",
	}
	jsonBody, _ = json.Marshal(loginBody)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// Тест 5: Создать юзера
func TestCreateUser_Success(t *testing.T) {
	setupTestDB()
	r := setupRouter()
	r.POST("/users", CreateUser)

	body := map[string]string{
		"name":  "Алибек",
		"email": "alibek@mail.com",
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

// Тест 6: Список юзеров
func TestListUsers_Success(t *testing.T) {
	setupTestDB()
	r := setupRouter()
	r.GET("/users", ListUsers)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// Тест 7: Создать план
func TestCreatePlan_Success(t *testing.T) {
	setupTestDB()
	r := setupRouter()
	r.POST("/plans", CreatePlan)

	body := map[string]interface{}{
		"name":          "Basic",
		"price":         9.99,
		"billing_cycle": "monthly",
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/plans", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

// Тест 8: Создать план без цены
func TestCreatePlan_MissingPrice(t *testing.T) {
	setupTestDB()
	r := setupRouter()
	r.POST("/plans", CreatePlan)

	body := map[string]interface{}{
		"name":          "Basic",
		"billing_cycle": "monthly",
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/plans", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// Тест 9: Список планов
func TestListPlans_Success(t *testing.T) {
	setupTestDB()
	r := setupRouter()
	r.GET("/plans", ListPlans)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/plans", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// Тест 10: Юзер не найден
func TestGetUserByID_NotFound(t *testing.T) {
	setupTestDB()
	r := setupRouter()
	r.GET("/users/:id", GetUserByID)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users/999", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
