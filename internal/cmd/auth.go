// Package cmd contains the CLI command definitions.
package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/narvanalabs/narvana-cli/internal/config"
)

var loginCmd = &cobra.Command{
	Use:   "login [api-url]",
	Short: "Authenticate with the Narvana platform",
	Long: `Authenticate with the Narvana platform.

If no API URL is provided, it will try to auto-detect a local instance.
Opens a browser for authentication and waits for approval.`,
	RunE: runLogin,
}

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove stored credentials",
	Long:  `Remove stored credentials from ~/.narvana/config.yaml.`,
	RunE:  runLogout,
}

func init() {
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
}

func runLogin(cmd *cobra.Command, args []string) error {
	var apiURL string

	if len(args) > 0 {
		apiURL = args[0]
	} else {
		// Try to auto-detect
		apiURL = detectAPIURL()
		if apiURL == "" {
			fmt.Println("Could not auto-detect API. Please provide the URL:")
			reader := bufio.NewReader(os.Stdin)
			fmt.Print("API URL: ")
			input, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("failed to read input: %w", err)
			}
			apiURL = strings.TrimSpace(input)
		} else {
			fmt.Printf("Found Narvana at %s\n", apiURL)
		}
	}

	if !strings.HasPrefix(apiURL, "http") {
		apiURL = "http://" + apiURL
	}

	// Start device auth flow
	fmt.Println("Starting authentication...")

	deviceResp, err := startDeviceAuth(apiURL)
	if err != nil {
		return fmt.Errorf("failed to start auth: %w", err)
	}

	// Show the code and open browser
	authURL := fmt.Sprintf("%s/auth/device?code=%s", apiURL, deviceResp.UserCode)
	fmt.Printf("\nYour code: %s\n", strings.ToUpper(deviceResp.UserCode))
	fmt.Printf("Opening browser to: %s\n", authURL)

	if err := openBrowser(authURL); err != nil {
		fmt.Printf("\nCouldn't open browser. Please visit:\n%s\n", authURL)
	}

	fmt.Println("\nWaiting for authorization...")

	// Poll for token
	ctx, cancel := context.WithTimeout(cmd.Context(), time.Duration(deviceResp.ExpiresIn)*time.Second)
	defer cancel()

	token, err := pollForToken(ctx, apiURL, deviceResp.DeviceCode, deviceResp.Interval)
	if err != nil {
		return fmt.Errorf("authorization failed: %w", err)
	}

	// Save configuration
	cfg := &config.Config{
		APIURL: apiURL,
		Token:  token,
	}

	if err := cfgManager.Save(cfg); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}

	fmt.Println("\n✓ Successfully logged in!")
	fmt.Printf("Configuration saved to %s\n", cfgManager.ConfigPath())
	return nil
}

type deviceAuthResponse struct {
	DeviceCode string `json:"device_code"`
	UserCode   string `json:"user_code"`
	ExpiresIn  int    `json:"expires_in"`
	Interval   int    `json:"interval"`
}

func startDeviceAuth(apiURL string) (*deviceAuthResponse, error) {
	resp, err := http.Post(apiURL+"/auth/device/start", "application/json", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned %d", resp.StatusCode)
	}

	var result deviceAuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

func pollForToken(ctx context.Context, apiURL, deviceCode string, interval int) (string, error) {
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("authorization timed out")
		case <-ticker.C:
			resp, err := http.Get(apiURL + "/auth/device/poll?device_code=" + deviceCode)
			if err != nil {
				continue
			}

			var result struct {
				Token string `json:"token"`
				Error string `json:"error"`
			}
			json.NewDecoder(resp.Body).Decode(&result)
			resp.Body.Close()

			switch resp.StatusCode {
			case http.StatusOK:
				return result.Token, nil
			case http.StatusAccepted:
				// Still pending, continue polling
				fmt.Print(".")
			case http.StatusGone:
				return "", fmt.Errorf("code expired")
			default:
				if result.Error != "" {
					return "", fmt.Errorf("%s", result.Error)
				}
			}
		}
	}
}

func detectAPIURL() string {
	// Try common local addresses
	candidates := []string{
		"localhost:8080",
		"127.0.0.1:8080",
	}

	// Also try to get local IP
	if ip := getLocalIP(); ip != "" {
		candidates = append(candidates, ip+":8080")
	}

	for _, addr := range candidates {
		if checkHealth("http://" + addr) {
			return "http://" + addr
		}
	}
	return ""
}

func checkHealth(apiURL string) bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(apiURL + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return ""
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return fmt.Errorf("unsupported platform")
	}
	return cmd.Start()
}

func runLogout(cmd *cobra.Command, args []string) error {
	if err := cfgManager.Clear(); err != nil {
		return fmt.Errorf("failed to clear credentials: %w", err)
	}

	fmt.Println("Successfully logged out!")
	return nil
}
