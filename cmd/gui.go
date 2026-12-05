package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/vikrezdev/phpvm/internal/gui"
	"github.com/spf13/cobra"
)

var guiPort int
var guiNoBrowser bool

var guiCmd = &cobra.Command{
	Use:     "gui",
	Aliases: []string{"tray", "dashboard"},
	Short:   "Launch the phpvm Desktop Web Dashboard",
	Long:    "Starts the local phpvm Web Dashboard and System Tray server for visual project and service orchestration.",
	RunE: func(cmd *cobra.Command, args []string) error {
		srv := gui.NewServer(guiPort)
		url, err := srv.Start()
		if err != nil {
			return err
		}

		fmt.Println("phpvm Desktop Dashboard started")
		fmt.Printf("Dashboard URL: %s\n", url)

		if !guiNoBrowser {
			openBrowser(url)
		}

		fmt.Println("Press Ctrl+C to stop the dashboard server.")
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig

		fmt.Println("\nStopping dashboard server...")
		return nil
	},
}

func init() {
	guiCmd.Flags().IntVarP(&guiPort, "port", "p", 23400, "Port for dashboard web server")
	guiCmd.Flags().BoolVar(&guiNoBrowser, "no-browser", false, "Do not automatically open browser")
	rootCmd.AddCommand(guiCmd)
}

func openBrowser(url string) {
	var err error
	switch runtime.GOOS {
	case "windows":
		err = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		err = exec.Command("xdg-open", url).Start()
	}
	if err != nil {
		fmt.Printf("Could not auto-open browser: %v\n", err)
	}
}
