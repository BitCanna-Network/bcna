package main

import (
	"fmt"
	"os"

	clienthelpers "cosmossdk.io/client/v2/helpers"
	svrcmd "github.com/cosmos/cosmos-sdk/server/cmd"

	"github.com/BitCanna-Network/bcna/app"
	"github.com/BitCanna-Network/bcna/cmd/bcnad/cmd"
)

func main() {
	rootCmd := cmd.NewRootCmd()
	if err := svrcmd.Execute(rootCmd, clienthelpers.EnvPrefix, app.DefaultNodeHome); err != nil {
		if _, writeErr := fmt.Fprintln(rootCmd.OutOrStderr(), err); writeErr != nil {
			panic(writeErr)
		}
		os.Exit(1)
	}
}
