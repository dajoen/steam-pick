package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/dajoen/steam-pick/internal/llm"
	"github.com/spf13/cobra"
)

var llmCmd = &cobra.Command{
	Use:   "llm",
	Short: "Manage LLM integration",
}

var llmCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Check LLM connection",
	Run: func(cmd *cobra.Command, args []string) {
		client := llmClient()
		model := llmModel()

		fmt.Printf("Checking LLM connection (%s)...\n", cfg.llmBackend())
		if err := client.Check(context.Background()); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Connection successful.")

		if model != "" {
			fmt.Printf("Checking generation with model %s...\n", model)
			res, err := client.Generate(context.Background(), "Hello")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Response: %s\n", res)
		}
	},
}

func llmClient() llm.Client {
	return llm.NewClient(llm.Config{
		Backend:    cfg.llmBackend(),
		BaseURL:    cfg.LLMBaseURL,
		APIKey:     cfg.LLMAPIKey,
		Model:      cfg.LLMModel,
		EmbedModel: cfg.LLMEmbedModel,
	})
}

func llmModel() string {
	return cfg.LLMModel
}

func init() {
	rootCmd.AddCommand(llmCmd)
	llmCmd.AddCommand(llmCheckCmd)
}
