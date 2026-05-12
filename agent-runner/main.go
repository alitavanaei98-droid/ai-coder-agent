package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

// --- Variable Declarations (Top Level) ---
var rootCmd = &cobra.Command{
	Use:   "agent-runner",
	Short: "A CLI to manage and interact with the Agentic Tower system.",
}

var workerStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Compiles and starts the main Temporal worker process.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Starting Agentic Tower worker...")
		runCmd := exec.Command("go", "run", "../main.go")
		runCmd.Stdout = os.Stdout
		runCmd.Stderr = os.Stderr
		if err := runCmd.Run(); err != nil {
			fmt.Printf("Error starting worker: %v\n", err)
			os.Exit(1)
		}
	},
}

var workflowStartCmd = &cobra.Command{
	Use:   "start [WorkflowName] [Input]",
	Short: "Starts a new workflow execution on Temporal Cloud.",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		workflowName := args[0]
		input := args[1]
		jsonInput := fmt.Sprintf("\"%s\"", input)
		fmt.Printf("Starting workflow '%s' with input: %s\n", workflowName, jsonInput)

		taskQueue := "COMMUNICATION_TASK_QUEUE"
		namespace := "scraper.hplax"
		cloudAddress := "scraper.hplax.tmprl.cloud:7233"
		certPath := "D:\\PROJECTS\\AI\\AI-Coder\\ai-coder\\client.pem"
		keyPath := "D:\\PROJECTS\\AI\\AI-Coder\\ai-coder\\client.key"

		runCmd := exec.Command("temporal", "workflow", "start",
			"--address", cloudAddress,
			"--namespace", namespace,
			"--tls-cert-path", certPath,
			"--tls-key-path", keyPath,
			"--task-queue", taskQueue,
			"--type", workflowName,
			"--workflow-id", "agentic-tower-final-run",
			"-i", jsonInput)

		output, err := runCmd.CombinedOutput()
		if err != nil {
			fmt.Printf("Error starting workflow: %v\n", err)
			fmt.Println(string(output))
			os.Exit(1)
		}
		fmt.Println(strings.TrimSpace(string(output)))
	},
}

var aiCoderGenerateCmd = &cobra.Command{
	Use:   "generate [BlueprintPath]",
	Short: "Triggers the AI Coder to generate a workflow.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		blueprintPath := args[0]
		jsonInput := fmt.Sprintf("\"%s\"", blueprintPath)
		fmt.Printf("Triggering AI Coder via harness workflow with blueprint: %s\n", blueprintPath)

		taskQueue := "AI_CODER_TASK_QUEUE"
		namespace := "scraper.hplax"
		cloudAddress := "scraper.hplax.tmprl.cloud:7233"
		certPath := "D:\\PROJECTS\\AI\\AI-Coder\\ai-coder\\client.pem"
		keyPath := "D:\\PROJECTS\\AI\\AI-Coder\\ai-coder\\client.key"

		runCmd := exec.Command("temporal", "workflow", "start",
			"--address", cloudAddress,
			"--namespace", namespace,
			"--tls-cert-path", certPath,
			"--tls-key-path", keyPath,
			"--task-queue", taskQueue,
			"--type", "AICoderHarnessWorkflow",
			"--workflow-id", "aicoder-generate-run",
			"-i", jsonInput)

		output, err := runCmd.CombinedOutput()
		if err != nil {
			fmt.Printf("Error running AI Coder harness: %v\n", err)
			fmt.Println(string(output))
			os.Exit(1)
		}
		fmt.Println("AI Coder harness workflow started successfully.")
		fmt.Println(strings.TrimSpace(string(output)))
	},
}

var masterStartCmd = &cobra.Command{
	Use:   "start-master [command]",
	Short: "Starts the master language-to-code workflow.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		command := args[0]
		jsonInput := fmt.Sprintf("\"%s\"", command)
		fmt.Printf("Starting Master Workflow with command: %s\n", command)

		taskQueue := "MASTER_TASK_QUEUE"
		namespace := "scraper.hplax"
		cloudAddress := "scraper.hplax.tmprl.cloud:7233"
		certPath := "D:\\PROJECTS\\AI\\AI-Coder\\ai-coder\\client.pem"
		keyPath := "D:\\PROJECTS\\AI\\AI-Coder\\ai-coder\\client.key"

		runCmd := exec.Command("temporal", "workflow", "start",
			"--address", cloudAddress,
			"--namespace", namespace,
			"--tls-cert-path", certPath,
			"--tls-key-path", keyPath,
			"--task-queue", taskQueue,
			"--type", "MasterWorkflow",
			"--workflow-id", "master-run-001",
			"-i", jsonInput)

		output, err := runCmd.CombinedOutput()
		if err != nil {
			fmt.Printf("Error starting master workflow: %v\n", err)
			fmt.Println(string(output))
			os.Exit(1)
		}
		fmt.Println("Master workflow started successfully.")
		fmt.Println(strings.TrimSpace(string(output)))
	},
}

// --- Main Function ---
func main() {
	var workerCmd = &cobra.Command{Use: "worker", Short: "Manage the worker process"}
	var workflowCmd = &cobra.Command{Use: "workflow", Short: "Interact with workflows"}
	var aiCoderCmd = &cobra.Command{Use: "aicoder", Short: "Interact with the AI Coder"}
	var masterCmd = &cobra.Command{Use: "master", Short: "Run the master workflow"}

	workerCmd.AddCommand(workerStartCmd)
	workflowCmd.AddCommand(workflowStartCmd)
	aiCoderCmd.AddCommand(aiCoderGenerateCmd)
	masterCmd.AddCommand(masterStartCmd)

	rootCmd.AddCommand(workerCmd)
	rootCmd.AddCommand(workflowCmd)
	rootCmd.AddCommand(aiCoderCmd)
	rootCmd.AddCommand(masterCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
