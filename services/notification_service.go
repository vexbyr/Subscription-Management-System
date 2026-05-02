package services

import (
	"fmt"
	"log"

	"github.com/go-resty/resty/v2"
)

type NotificationService struct {
	client *resty.Client
}

type NotificationPayload struct {
	UserEmail string `json:"user_email"`
	UserName  string `json:"user_name"`
	PlanName  string `json:"plan_name"`
	Event     string `json:"event"`
	Message   string `json:"message"`
}

func NewNotificationService() *NotificationService {
	client := resty.New().
		SetBaseURL("https://jsonplaceholder.typicode.com").
		SetHeader("Content-Type", "application/json")

	return &NotificationService{client: client}
}

func (s *NotificationService) SendSubscriptionCreated(userEmail, userName, planName string) {
	payload := NotificationPayload{
		UserEmail: userEmail,
		UserName:  userName,
		PlanName:  planName,
		Event:     "subscription_created",
		Message:   fmt.Sprintf("Привет %s! Вы подписались на план %s", userName, planName),
	}

	resp, err := s.client.R().
		SetBody(payload).
		Post("/posts")

	if err != nil {
		log.Printf("failed to send notification: %v", err)
		return
	}

	log.Printf("notification sent: status=%d event=%s user=%s", resp.StatusCode(), payload.Event, userEmail)
}

func (s *NotificationService) SendSubscriptionCancelled(userEmail, userName, planName string) {
	payload := NotificationPayload{
		UserEmail: userEmail,
		UserName:  userName,
		PlanName:  planName,
		Event:     "subscription_cancelled",
		Message:   fmt.Sprintf("Привет %s! Ваша подписка на план %s отменена", userName, planName),
	}

	resp, err := s.client.R().
		SetBody(payload).
		Post("/posts")

	if err != nil {
		log.Printf("failed to send notification: %v", err)
		return
	}

	log.Printf("notification sent: status=%d event=%s user=%s", resp.StatusCode(), payload.Event, userEmail)
}
