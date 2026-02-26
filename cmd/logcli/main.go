package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/smitlila/logagg/internal/model"
	"github.com/spf13/cobra"
)

var (
	serverAddr string
	httpClient = &http.Client{Timeout: 30 * time.Second}
)

func main() {
	root := &cobra.Command{
		Use:   "logcli",
		Short: "logagg CLI — ship, search, and tail logs",
	}
	root.PersistentFlags().StringVar(&serverAddr, "server", "http://localhost:8080", "logagg server address")

	root.AddCommand(shipCmd(), searchCmd(), tailCmd())

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

// ── ship ──────────────────────────────────────────────────────────────────────

func shipCmd() *cobra.Command {
	var (
		service  string
		severity string
		filePath string
	)

	cmd := &cobra.Command{
		Use:   "ship",
		Short: "Ship logs to the server (reads from file or stdin)",
		Example: `  echo '{"service":"app","message":"hello"}' | logcli ship
  logcli ship --file app.log --service myapp --severity INFO`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var r io.Reader
			if filePath != "" && filePath != "-" {
				f, err := os.Open(filePath)
				if err != nil {
					return fmt.Errorf("open file: %w", err)
				}
				defer f.Close()
				r = f
			} else {
				r = os.Stdin
			}

			endpoint := serverAddr + "/api/logs"
			var sent, failed int

			scanner := bufio.NewScanner(r)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if line == "" {
					continue
				}

				var payload map[string]interface{}
				// Try JSON first; fall back to plain-text.
				if err := json.Unmarshal([]byte(line), &payload); err != nil {
					payload = map[string]interface{}{
						"message":   line,
						"service":   service,
						"severity":  severity,
						"timestamp": time.Now().UTC().Format(time.RFC3339Nano),
					}
				} else {
					if _, ok := payload["service"]; !ok && service != "" {
						payload["service"] = service
					}
					if _, ok := payload["severity"]; !ok && severity != "" {
						payload["severity"] = severity
					}
					if _, ok := payload["timestamp"]; !ok {
						payload["timestamp"] = time.Now().UTC().Format(time.RFC3339Nano)
					}
				}

				body, _ := json.Marshal(payload)
				resp, err := httpClient.Post(endpoint, "application/json", bytes.NewReader(body))
				if err != nil {
					fmt.Fprintf(os.Stderr, "send error: %v\n", err)
					failed++
					continue
				}
				resp.Body.Close()
				if resp.StatusCode >= 300 {
					fmt.Fprintf(os.Stderr, "server rejected (HTTP %d): %s\n", resp.StatusCode, line)
					failed++
					continue
				}
				sent++
			}

			fmt.Printf("shipped: %d  failed: %d\n", sent, failed)
			return scanner.Err()
		},
	}

	cmd.Flags().StringVar(&service, "service", "", "default service name for plain-text lines")
	cmd.Flags().StringVar(&severity, "severity", "INFO", "default severity for plain-text lines")
	cmd.Flags().StringVarP(&filePath, "file", "f", "-", "log file to ship (default: stdin)")
	return cmd
}

// ── search ────────────────────────────────────────────────────────────────────

func searchCmd() *cobra.Command {
	var (
		service  string
		severity string
		from     string
		to       string
		limit    int
		raw      bool
	)

	cmd := &cobra.Command{
		Use:   "search [query]",
		Short: "Search logs on the server",
		Example: `  logcli search "timeout"
  logcli search --service auth --severity ERROR
  logcli search "payment" --from 2025-01-01T00:00:00Z --limit 50`,
		RunE: func(cmd *cobra.Command, args []string) error {
			params := url.Values{}
			if len(args) > 0 {
				params.Set("q", strings.Join(args, " "))
			}
			if service != "" {
				params.Set("service", service)
			}
			if severity != "" {
				params.Set("severity", strings.ToUpper(severity))
			}
			if from != "" {
				params.Set("from", from)
			}
			if to != "" {
				params.Set("to", to)
			}
			params.Set("limit", fmt.Sprint(limit))

			resp, err := httpClient.Get(serverAddr + "/api/logs/search?" + params.Encode())
			if err != nil {
				return fmt.Errorf("request failed: %w", err)
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("server error %d: %s", resp.StatusCode, body)
			}

			if raw {
				fmt.Println(string(body))
				return nil
			}

			var result struct {
				Count   int               `json:"count"`
				Entries []*model.LogEntry `json:"entries"`
			}
			if err := json.Unmarshal(body, &result); err != nil {
				fmt.Println(string(body))
				return nil
			}

			if len(result.Entries) == 0 {
				fmt.Println("no results")
				return nil
			}

			fmt.Printf("%-30s %-6s %-20s %s\n", "TIMESTAMP", "SEV", "SERVICE", "MESSAGE")
			fmt.Println(strings.Repeat("─", 90))
			for _, e := range result.Entries {
				fmt.Printf("%-30s %-6s %-20s %s\n",
					e.Timestamp.Format("2006-01-02T15:04:05.000Z"),
					e.Severity.String(),
					e.Service,
					e.Message,
				)
			}
			fmt.Printf("\n%d result(s)\n", result.Count)
			return nil
		},
	}

	cmd.Flags().StringVar(&service, "service", "", "filter by service")
	cmd.Flags().StringVar(&severity, "severity", "", "filter by severity (DEBUG|INFO|WARN|ERROR|FATAL)")
	cmd.Flags().StringVar(&from, "from", "", "start time (RFC3339)")
	cmd.Flags().StringVar(&to, "to", "", "end time (RFC3339)")
	cmd.Flags().IntVar(&limit, "limit", 100, "max results")
	cmd.Flags().BoolVar(&raw, "raw", false, "print raw JSON response")
	return cmd
}

// ── tail ──────────────────────────────────────────────────────────────────────

func tailCmd() *cobra.Command {
	var (
		service  string
		severity string
	)

	cmd := &cobra.Command{
		Use:   "tail",
		Short: "Live-tail logs from the server via WebSocket",
		Example: `  logcli tail
  logcli tail --service auth --severity ERROR`,
		RunE: func(cmd *cobra.Command, args []string) error {
			wsBase := strings.Replace(serverAddr, "http://", "ws://", 1)
			wsBase = strings.Replace(wsBase, "https://", "wss://", 1)

			params := url.Values{}
			if service != "" {
				params.Set("service", service)
			}
			if severity != "" {
				params.Set("severity", strings.ToUpper(severity))
			}

			wsURL := wsBase + "/ws/tail?" + params.Encode()
			conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
			if err != nil {
				return fmt.Errorf("connect to %s: %w", wsURL, err)
			}
			defer conn.Close()

			fmt.Fprintf(os.Stderr, "connected — tailing (Ctrl+C to stop)\n")
			fmt.Printf("%-30s %-6s %-20s %s\n", "TIMESTAMP", "SEV", "SERVICE", "MESSAGE")
			fmt.Println(strings.Repeat("─", 90))

			for {
				_, msg, err := conn.ReadMessage()
				if err != nil {
					if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
						return nil
					}
					return fmt.Errorf("read: %w", err)
				}
				var e model.LogEntry
				if err := json.Unmarshal(msg, &e); err != nil {
					fmt.Println(string(msg))
					continue
				}
				fmt.Printf("%-30s %-6s %-20s %s\n",
					e.Timestamp.Format("2006-01-02T15:04:05.000Z"),
					e.Severity.String(),
					e.Service,
					e.Message,
				)
			}
		},
	}

	cmd.Flags().StringVar(&service, "service", "", "filter by service")
	cmd.Flags().StringVar(&severity, "severity", "", "filter by severity")
	return cmd
}
