package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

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
	serve := flag.Bool("serve", false, "run the agent as a server")
	question := flag.String("q", "what is the last version of go lang", "question for the agent")
	flag.Parse()
	if *serve {
		runner, err := newRunner()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		log.Println("Starting agent server...")
		if err := runServer(runner); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(*question); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runServer(runner *agentpkg.Runner) error {
	server := &http.Server{
		Addr:              ":8081",
		Handler:           newHandler(runner),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("HTTP server listening on :8081")

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("HTTP server error: %w", err)
	}
	return nil
}

func newHandler(runner *agentpkg.Runner) http.Handler {
	type request struct {
		Question string `json:"question"`
	}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if runner == nil {
			http.Error(w, "runner not initialized", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ready"))
	})
	mux.HandleFunc("POST /investigate", func(w http.ResponseWriter, r *http.Request) {
		if runner == nil {
			http.Error(w, "runner not initialized", http.StatusServiceUnavailable)
			return
		}
		req := &request{}
		err := json.NewDecoder(r.Body).Decode(req)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to decode request: %v", err), http.StatusBadRequest)
			return
		}
		req.Question = strings.TrimSpace(req.Question)
		if req.Question == "" {
			http.Error(w, "question cannot be empty", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		defer cancel()
		answer, err := runner.Run(ctx, req.Question)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to run agent: %v", err), http.StatusInternalServerError)
			return
		}
		response := map[string]string{"answer": answer}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	return mux
}

func newRunner() (*agentpkg.Runner, error) {
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("error loading .env file: %w", err)
		}
	}
	llm, err := newLLM()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize LLM: %w", err)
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
		agentTools = append(
			agentTools,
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
	return runner, nil
}

func run(question string) error {
	runner, err := newRunner()
	if err != nil {
		return fmt.Errorf("failed to create runner: %w", err)
	}
	ctx := context.Background()

	answer, err := runner.Run(ctx, question)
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
