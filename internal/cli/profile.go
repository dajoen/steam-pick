package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/dajoen/steam-pick/internal/db"
	"github.com/dajoen/steam-pick/internal/llm"
	"github.com/spf13/cobra"
)

var (
	profileRecencyHalfLifeDays int
	profileMinHours            int
	profileOutput              string
	profileTopGames            int
	profileDescribe            bool
)

type kv struct {
    Key   string
    Value float64
}

var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "Analyze taste profile",
	Run: func(cmd *cobra.Command, args []string) {
		database, err := db.New("steam-pick")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer func() { _ = database.Close() }()

		games, err := database.GetGamesWithDetails()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching games: %v\n", err)
			os.Exit(1)
		}

		genreScores := make(map[string]float64)

		// Collect raw playtime for top‑games ranking
		type gamePlay struct {
			Name   string
			Hours  float64
			Last   int64
		}
		var topGamesList []gamePlay

		now := time.Now().Unix()
		halfLifeSecs := float64(profileRecencyHalfLifeDays * 24 * 3600)

		for _, g := range games {
			playtimeHours := float64(g.PlaytimeForever) / 60.0
			if playtimeHours < float64(profileMinHours) {
				continue
			}

			weight := playtimeHours
			if g.RTimeLastPlayed > 0 && profileRecencyHalfLifeDays > 0 {
				ageSecs := float64(now - int64(g.RTimeLastPlayed))
				decay := math.Pow(0.5, ageSecs/halfLifeSecs)
				weight *= decay
			}

			var genres []struct {
				Description string `json:"description"`
			}
			if err := json.Unmarshal([]byte(g.Genres), &genres); err != nil {
				continue
			}

			for _, genre := range genres {
				genreScores[genre.Description] += weight
			}

			// Store for top‑games (raw hours, no decay)
			topGamesList = append(topGamesList, gamePlay{Name: g.Name, Hours: playtimeHours, Last: int64(g.RTimeLastPlayed)})
		}

		// Sort by score
		var ss []kv
		for k, v := range genreScores {
			ss = append(ss, kv{k, v})
		}
		sort.Slice(ss, func(i, j int) bool {
			return ss[i].Value > ss[j].Value
		})

		if profileOutput == "json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(ss); err != nil {
				fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
				os.Exit(1)
			}
		} else {
			fmt.Println("Taste Profile (Weighted by Playtime & Recency):")
			fmt.Printf("%-30s %s\n", "Genre", "Score")
			fmt.Println("---------------------------------------------")
			for _, kv := range ss {
				fmt.Printf("%-30s %.2f\n", kv.Key, kv.Value)
			}
		}

		// ---------- Top played games ----------
		if profileTopGames > 0 {
			// Sort by raw playtime hours descending
			sort.Slice(topGamesList, func(i, j int) bool {
				return topGamesList[i].Hours > topGamesList[j].Hours
			})
			limit := profileTopGames
			if limit > len(topGamesList) {
				limit = len(topGamesList)
			}
			fmt.Printf("\nTop %d Played Games (by hours):\n", limit)
			fmt.Printf("%-40s %-6s %s\n", "Game", "Hours", "Last Played")
			fmt.Println(strings.Repeat("-", 70))
			for i := 0; i < limit; i++ {
				g := topGamesList[i]
				last := "-"
				if g.Last > 0 {
					last = time.Unix(g.Last, 0).Format("2006-01-02")
				}
				fmt.Printf("%-40s %-6.1f %s\n", g.Name, g.Hours, last)
			}
		}
		// ---------- Optional LLM description ----------
		if profileDescribe {
			cfg := llm.Config{BaseURL: llmBaseURL, Model: llmModel}
			ctx := context.Background()
			desc, err := generateProfileDescription(ctx, cfg, ss)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: LLM description failed: %v\n", err)
			} else {
				fmt.Printf("\nProfile Summary:\n%s\n", desc)
				// Store description in DB as a separate key
				if err := database.UpsertTasteProfile("description", desc); err != nil {
					fmt.Fprintf(os.Stderr, "Warning: Failed to save description: %v\n", err)
				}
			}
		}

		profileJSON, _ := json.Marshal(ss)
		if err := database.UpsertTasteProfile("genres", string(profileJSON)); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to save profile: %v\n", err)
		}
	},
}

func generateProfileDescription(ctx context.Context, cfg llm.Config, genreScores []kv) (string, error) {
    // Marshal genre scores to JSON for the LLM prompt
    data, err := json.Marshal(genreScores)
    if err != nil {
        return "", err
    }
    prompt := fmt.Sprintf(`You are a friendly gaming assistant. Based on the following genre scores (JSON), produce a short paragraph (2-3 sentences) describing the player's gaming taste. Highlight the dominant genres and overall play style.

%s`, string(data))
    client := llm.NewOllamaClient(cfg)
    return client.Generate(ctx, prompt)
}

func init() {
	rootCmd.AddCommand(profileCmd)
	profileCmd.Flags().IntVar(&profileRecencyHalfLifeDays, "recency-half-life-days", 365, "Half-life in days for recency decay")
	profileCmd.Flags().IntVar(&profileMinHours, "min-hours", 1, "Minimum playtime in hours to consider")
	profileCmd.Flags().StringVar(&profileOutput, "output", "table", "Output format 'table' or 'json'")
	profileCmd.Flags().IntVar(&profileTopGames, "top-games", 5, "Number of most‑played games to list")
	profileCmd.Flags().BoolVar(&profileDescribe, "describe", false, "Generate LLM profile description")
	profileCmd.Flags().StringVar(&llmModel, "llm-model", "gpt-oss-120b", "LLM model for description generation")
}
