package main

import (
	"bufio"
	"fmt"
	"go.uber.org/zap"
	"inmemorydb/internal/deps"
	"inmemorydb/internal/entity"
	"os"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		fmt.Printf("Error in initialization of logger: %v\n", err)
		return
	}
	defer logger.Sync()

	logger.Info("Starting app")

	work := deps.InitDependencies(logger)
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Enter a message (or 'exit' for exit):")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		text := scanner.Text()

		if text == "exit" {
			fmt.Println("Exit...")
			break
		}
		dataContext := &entity.Context{
			Input: text,
		}
		err := work.PipelineAction(dataContext)
		if err != nil {
			fmt.Printf("There's an error: %s\n", err)
		} else {
			if dataContext.Result != "" {
				fmt.Println(dataContext.Result)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Reading error:", err)
	}
}
