package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
)

type Task struct {
	Id        int    `json:"id"`
	Completed bool   `json:"completed"`
	Body      string `json:"body"`
}

func main() {
	fmt.Println("Hello World")
	app := fiber.New()

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	PORT := os.Getenv("PORT")

	taskList := []Task{}

	app.Get(`/api/tasks`, func(c *fiber.Ctx) error {
		return c.Status(200).JSON(taskList)
	})

	app.Post(`/api/task`, func(c *fiber.Ctx) error {
		task := &Task{} // {id: 0, completed: false, body: ``}

		if err := c.BodyParser(task); err != nil {
			return err
		}

		task.Id = len(taskList) + 1
		taskList = append(taskList, *task)

		return c.Status(201).JSON(task)
	})

	app.Patch(`/api/task/:id`, func(c *fiber.Ctx) error {
		id := c.Params("id")

		for i, task := range taskList {
			if fmt.Sprint(task.Id) == id {
				taskList[i].Completed = true
				return c.Status(200).JSON(taskList[i])
			}
		}

		return c.Status(404).JSON(fiber.Map{"error": `Task not found!`})
	})

	app.Delete(`/api/task/:id`, func(c *fiber.Ctx) error {
		id := c.Params("id")

		for i, task := range taskList {
			if fmt.Sprint(task.Id) == id {
				taskList = append(taskList[:i], taskList[i+1:]...)
				return c.Status(200).JSON(fiber.Map{`success`: true})
			}
		}

		return c.Status(404).JSON(fiber.Map{"error": `Task not found!`})
	})

	log.Fatal(app.Listen(`:` + PORT))
}
