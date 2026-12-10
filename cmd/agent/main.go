package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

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
	llm, err := newLLM()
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
	question := flag.String("q", "what is the last version of go lang", "question for the agent")
	flag.Parse()
	answer, err := chains.Run(ctx, excuter, *question, chains.WithMaxTokens(512))
	log.Println(answer)
	return err
}

func newLLM() (*openai.LLM, error) {
	if baseURL := os.Getenv("OLLAMA_BASE_URL"); baseURL != "" {
		endpoint := strings.TrimRight(baseURL, "/")
		if !strings.HasSuffix(endpoint, "/v1") {
			endpoint += "/v1"
		}
		model := os.Getenv("OLLAMA_MODEL")
		if model == "" {
			model = "llama3.1"
		}
		log.Printf("using Ollama model %q at %s", model, endpoint)
		return openai.New(
			openai.WithModel(model),
			openai.WithBaseURL(endpoint),
			openai.WithToken("ollama"),
		)
	}

	apikey := os.Getenv("GROQ_API_KEY")
	if apikey == "" {
		return nil, fmt.Errorf("set OLLAMA_BASE_URL for a local model or GROQ_API_KEY")
	}
	log.Printf("using Groq model %q", "openai/gpt-oss-20b")
	return openai.New(
		openai.WithModel("openai/gpt-oss-20b"),
		openai.WithBaseURL("https://api.groq.com/openai/v1"),
		openai.WithToken(apikey),
	)
}
