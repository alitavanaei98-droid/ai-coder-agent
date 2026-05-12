package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"agentic-tower/metacoder"
	"github.com/gorilla/websocket"
)

// --- WebSocket Hub ---
// The Hub manages all active client connections.
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true }, // Allow all origins for dev
}

type Hub struct {
	clients map[*websocket.Conn]bool
	mu      sync.Mutex
	logger  *slog.Logger
}

func newHub(logger *slog.Logger) *Hub {
	return &Hub{
		clients: make(map[*websocket.Conn]bool),
		logger:  logger,
	}
}

// broadcast sends a message to all connected clients.
func (h *Hub) broadcast(messageType int, data []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		if err := client.WriteMessage(messageType, data); err != nil {
			h.logger.Error("broadcast write error", "error", err)
			client.Close()
			delete(h.clients, client)
		}
	}
}

// --- Main Application ---
type App struct {
	logger      *slog.Logger
	hub         *Hub
	interpreter *metacoder.Interpreter
	planner     *metacoder.Planner
	diagrammer  *metacoder.Diagrammer
	modifier    *metacoder.Modifier
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	hub := newHub(logger)

	app := &App{
		logger:      logger,
		hub:         hub,
		interpreter: metacoder.NewInterpreter(logger),
		planner:     metacoder.NewPlanner(logger),
		diagrammer:  metacoder.NewDiagrammer(logger),
		modifier:    metacoder.NewModifier(logger),
	}

	// Use a proper router to avoid path conflicts
	mux := http.NewServeMux()

	// Serve the UI files
	fileServer := http.FileServer(http.Dir("./ui"))
	mux.Handle("/", fileServer)

	// Handle WebSocket connections
	mux.HandleFunc("/ws", app.handleWebSocket)

	// The /generate endpoint is now triggered via WebSocket message
	// but we could keep it as a fallback if needed.

	logger.Info("Starting server with WebSocket support on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		logger.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}

// handleWebSocket upgrades HTTP connections to WebSocket connections.
func (app *App) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		app.logger.Error("websocket upgrade error", "error", err)
		return
	}
	defer conn.Close()

	// Register new client
	app.hub.mu.Lock()
	app.hub.clients[conn] = true
	app.hub.mu.Unlock()
	app.logger.Info("New client connected via WebSocket")

	// Listen for messages from the client
	for {
		messageType, p, err := conn.ReadMessage()
		if err != nil {
			app.logger.Info("client disconnected", "error", err)
			break
		}
		// We expect a JSON message with a prompt
		go app.handleGenerationRequest(p)
		if err := conn.WriteMessage(messageType, []byte("Request received. Starting generation...")); err != nil {
			app.logger.Error("ack write error", "error", err)
			break
		}
	}

	// Unregister client
	app.hub.mu.Lock()
	delete(app.hub.clients, conn)
	app.hub.mu.Unlock()
}

// handleGenerationRequest contains the agent generation logic, now with live feedback.
func (app *App) handleGenerationRequest(promptBytes []byte) {
	// 1. Decode the prompt
	var promptReq metacoder.PromptRequest
	if err := json.Unmarshal(promptBytes, &promptReq); err != nil {
		app.hub.broadcast(websocket.TextMessage, []byte("Error: Invalid prompt format"))
		return
	}
	app.logger.Info("Received generation request via WebSocket", "prompt", promptReq.Prompt)

	// 2. Interpret the prompt
	app.hub.broadcast(websocket.TextMessage, []byte("Status: Interpreting prompt..."))
	outputDir := "generated_agents/agent_" + time.Now().Format("20060102_150405")
	agentReqs, err := app.interpreter.InterpretPrompt(promptReq, outputDir)
	if err != nil {
		app.hub.broadcast(websocket.TextMessage, []byte("Error: "+err.Error()))
		return
	}

	// 3. Plan the agent code
	app.hub.broadcast(websocket.TextMessage, []byte("Status: Planning agent structure..."))
	codePlan, err := app.planner.PlanAgentCode(agentReqs)
	if err != nil {
		app.hub.broadcast(websocket.TextMessage, []byte("Error: Planning failed - "+err.Error()))
		return
	}

	// 4. Generate the DCM diagram
	app.hub.broadcast(websocket.TextMessage, []byte("Status: Generating DCM diagram..."))
	if err := app.diagrammer.GenerateDCMDiagram(agentReqs); err != nil {
		app.hub.broadcast(websocket.TextMessage, []byte("Error: Diagramming failed - "+err.Error()))
		return
	}

	// 5. Write the final agent file
	app.hub.broadcast(websocket.TextMessage, []byte("Status: Writing Go file..."))
	if err := app.modifier.WriteAgentFile(codePlan); err != nil {
		app.hub.broadcast(websocket.TextMessage, []byte("Error: File writing failed - "+err.Error()))
		return
	}

	// 6. Send final success message
	successMsg := fmt.Sprintf("Success! Agent '%s' created in %s", agentReqs.AgentName, outputDir)
	app.hub.broadcast(websocket.TextMessage, []byte(successMsg))
	app.logger.Info("--- AGENT GENERATION COMPLETE ---", "directory", outputDir)
}
