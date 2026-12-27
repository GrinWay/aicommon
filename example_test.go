package aicommon_test

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/grinway/aicommon"
)

func ExampleAgent_Run() {
	prompt := "What's the time in Moscow?"

	client := new(http.Client{
		Timeout: time.Second * 10,
	})

	agent := new(aicommon.Agent{
		URL:         "http://localhost:8080/v1/chat/completions",
		Model:       "Qwen3.5-2B-Unlocked-Q4_K_M",
		Client:      client,
		Iterations:  4,
		Temperature: 0.4,
	})

	// TOOLS
	err := agent.RegisterTools(
		TimeAwareAITool{},
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	// REQUEST PROCESSORS
	err = agent.RegisterRequestProcessors(
		AuthRequestProcessor("secret-llm-access-key"),
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	resp, err := agent.Run(
		context.Background(),
		"",
		prompt,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("SUCCESS")
	fmt.Println(resp)
}
