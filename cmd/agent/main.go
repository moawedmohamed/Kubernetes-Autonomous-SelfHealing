package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/moawedmohamed/go-ai-agent/internal/tools"
	kube "github.com/moawedmohamed/go-ai-agent/internal/tools/kubernetes"
	deployment "github.com/moawedmohamed/go-ai-agent/internal/tools/kubernetes/deployment"
	pods "github.com/moawedmohamed/go-ai-agent/internal/tools/kubernetes/pods"
	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms/openai"
	ltools "github.com/tmc/langchaingo/tools"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
	apikey := os.Getenv("GROQ_API_KEY")
	llm, err := openai.New(
		openai.WithModel("openai/gpt-oss-20b"),
		openai.WithBaseURL("https://api.groq.com/openai/v1"),
		openai.WithToken(apikey),
	)
	if err != nil {
		log.Fatal(err)
	}
	searchBaseURL := os.Getenv("SEARXNG_BASE_URL")
	if searchBaseURL == "" {
		searchBaseURL = "http://localhost:8090/"
	}
	search := tools.SearXNGTool{
		BaseURL: searchBaseURL,
		Client:  http.DefaultClient,
	}
	agentTools := []ltools.Tool{
		ltools.Calculator{},
		search,
	}
	if kubeClient, err := kube.NewClient(); err != nil {
		log.Printf("kubernetes tools disabled: %v", err)
	} else {
		agentTools = append(agentTools,
			kube.GetClusterInfo{Client: kubeClient},
			pods.ListPods{Client: kubeClient},
			pods.GetPodDetails{Client: kubeClient},
			pods.GetPodEvents{Client: kubeClient},
			pods.GetPodLogs{Client: kubeClient},
			deployment.DeploymentInfoTool{Client: kubeClient},
			deployment.DeploymentStatusTool{Client: kubeClient},
			deployment.DeploymentEventsTool{Client: kubeClient},
			deployment.DeploymentHistory{Client: kubeClient},
		)
	}
	ctx := context.Background()
	agent := agents.NewOpenAIFunctionsAgent(llm, agentTools)
	excuter := agents.NewExecutor(agent, agents.WithMaxIterations(8))
	question := "what is the last version of go lang"
	answer, err := chains.Run(ctx, excuter, question, chains.WithMaxTokens(512))
	log.Println(answer)
	return err
}
