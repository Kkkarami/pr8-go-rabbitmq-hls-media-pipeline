package main

import (
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"

	"media-pipeline/model"
)

func main() {
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal("Не вдалося підключитися до RabbitMQ:", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("Не вдалося створити канал:", err)
	}
	defer ch.Close()

	queue, err := ch.QueueDeclare(
		"video_tasks",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Не вдалося створити чергу:", err)
	}

	task := model.VideoTask{
		ID:         uuid.NewString(),
		Filename:   "sample_video.mp4",
		Resolution: "720p",
		CreatedAt:  time.Now(),
	}

	body, err := json.Marshal(task)
	if err != nil {
		log.Fatal("Помилка кодування завдання:", err)
	}

	err = ch.Publish(
		"",
		queue.Name,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	)
	if err != nil {
		log.Fatal("Не вдалося відправити завдання:", err)
	}

	log.Printf("Завдання відправлено: %s", task.ID)
	log.Printf("Файл: %s | Роздільна здатність: %s", task.Filename, task.Resolution)
}