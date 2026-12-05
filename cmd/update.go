package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/vikrezdev/phpvm/registry"
	"github.com/spf13/cobra"
)

const registryURL = "https://raw.githubusercontent.com/vikrezdev/phpvm/main/registry/registry.json"

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update the phpvm runtime registry",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Print("Fetching latest registry... ")
		client := &http.Client{Timeout: 30 * time.Second}
		resp, err := client.Get(registryURL)
		if err != nil {
			return saveBundledRegistry(fmt.Sprintf("remote registry unavailable: %v", err))
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return saveBundledRegistry(fmt.Sprintf("remote registry returned HTTP %d", resp.StatusCode))
		}
		var reg registry.Registry
		if err := json.NewDecoder(resp.Body).Decode(&reg); err != nil {
			return fmt.Errorf("invalid registry data from server: %w", err)
		}
		if err := reg.Save(); err != nil {
			return fmt.Errorf("cannot save updated registry: %w", err)
		}
		fmt.Println("ok")
		fmt.Printf("Registry updated (schema v%d, %s)\n", reg.Schema, reg.UpdatedAt.Format("2006-01-02"))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}

func saveBundledRegistry(reason string) error {
	reg := registry.Default()
	if err := reg.Save(); err != nil {
		return fmt.Errorf("%s\ncannot save bundled registry: %w", reason, err)
	}
	fmt.Println("using bundled registry")
	fmt.Println(reason)
	fmt.Printf("Registry refreshed from bundled defaults (schema v%d, %s)\n", reg.Schema, reg.UpdatedAt.Format("2006-01-02"))
	return nil
}
