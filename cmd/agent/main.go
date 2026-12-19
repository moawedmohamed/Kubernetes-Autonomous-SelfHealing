package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	agentpkg "github.com/moawedmohamed/go-ai-agent/internal/agent"
	"github.com/moawedmohamed/go-ai-agent/internal/tools"
	cluster "github.com/moawedmohamed/go-ai-agent/internal/tools/kubernetes/cluster"
	deployment "github.com/moawedmohamed/go-ai-agent/internal/tools/kubernetes/deployment"
	ingress "github.com/moawedmohamed/go-ai-agent/internal/tools/kubernetes/ingress"
	pods "github.com/moawedmohamed/go-ai-agent/internal/tools/kubernetes/pods"
	services "github.com/moawedmohamed/go-ai-agent/internal/tools/kubernetes/services"
	storage "github.com/moawedmohamed/go-ai-agent/internal/tools/kubernetes/storage"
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
	if clients, err := cluster.NewClients(); err != nil {
		log.Printf("kubernetes tools disabled: %v", err)
	} else {
		kubeClient := clients.Kubernetes
		agentTools = append(agentTools,
			cluster.GetClusterInfo{Client: kubeClient},
			cluster.GetEvents{Client: kubeClient},
			cluster.GetNodeDetails{Client: kubeClient},
			pods.ListPods{Client: kubeClient},
			pods.GetPodDetails{Client: kubeClient},
			pods.GetPodEvents{Client: kubeClient},
			pods.GetPodLogs{Client: kubeClient},
			pods.GetMetrics{MetricsClient: clients.Metrics},
			services.GetService{Client: kubeClient},
			ingress.IngressClient{Client: kubeClient},
			storage.ListPVCs{Client: kubeClient},
			storage.PvcClient{Client: kubeClient},
			storage.GetPVCConditionsClient{Client: kubeClient},
			storage.GetPVCConsumersClient{Client: kubeClient},
			storage.GetPVCEventsClient{Client: kubeClient},
			storage.GetPVCUsage{Client: kubeClient},
			storage.PVClient{Client: kubeClient},
			storage.PVDetailsClient{Client: kubeClient},
			storage.PVEventsClient{Client: kubeClient},
			storage.ListStorageClasses{Client: kubeClient},
			storage.StorageClassDetailsClient{Client: kubeClient},
			deployment.DeploymentInfoTool{Client: kubeClient},
			deployment.DeploymentStatusTool{Client: kubeClient},
			deployment.DeploymentEventsTool{Client: kubeClient},
			deployment.GetReplicaSets{Client: kubeClient},
			deployment.DeploymentHistory{Client: kubeClient},
		)
	}
	ctx := context.Background()
	question := flag.String("q", "what is the last version of go lang", "question for the agent")
	flag.Parse()
	maxTokens := 2048
	if v := os.Getenv("LLM_MAX_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxTokens = n
		}
	}
	runner := &agentpkg.Runner{
		LLM:           llm,
		Tools:         agentTools,
		MaxIterations: 8,
		MaxTokens:     maxTokens,
		MaxObsChars:   6000,
	}
	answer, err := runner.Run(ctx, *question)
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
