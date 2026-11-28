
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"media-pipeline/model"
)

const workerCount = 3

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

	_, err = ch.QueueDeclare(
		"video_tasks",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Помилка створення черги:", err)
	}

	err = ch.Qos(workerCount, 0, false)
	if err != nil {
		log.Fatal("Помилка налаштування QoS:", err)
	}

	consumerTag := "video-worker"

	msgs, err := ch.Consume(
		"video_tasks",
		consumerTag,
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Помилка підписки на чергу:", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	var wg sync.WaitGroup

	for i := 1; i <= workerCount; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			for msg := range msgs {
				var task model.VideoTask

				if err := json.Unmarshal(msg.Body, &task); err != nil {
					log.Printf("[Worker %d] Помилка JSON: %v", id, err)

					if err := msg.Nack(false, false); err != nil {
						log.Printf("[Worker %d] Помилка NACK: %v", id, err)
					}

					continue
				}

				log.Printf(
					"[Worker %d] Обробка завдання %s: %s (%s)",
					id,
					task.ID,
					task.Filename,
					task.Resolution,
				)

				time.Sleep(2 * time.Second)

				if err := msg.Ack(false); err != nil {
					log.Printf("[Worker %d] Помилка ACK: %v", id, err)
					continue
				}

				log.Printf("[Worker %d] Завдання %s виконано", id, task.ID)
			}
		}(i)
	}

	log.Printf("Worker Pool запущено: %d воркери", workerCount)

	<-ctx.Done()

	log.Println("Отримано сигнал завершення. Очікування обробки повідомлень...")

	if err := ch.Cancel(consumerTag, false); err != nil {
		log.Printf("Помилка скасування Consumer: %v", err)
	}

	wg.Wait()

	log.Println("Worker Pool зупинено")
}
