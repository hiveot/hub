package actioncli

import (
	"context"
	"fmt"

	"github.com/hiveot/hivekit/go/api"
	corecipe "github.com/hiveot/hivekit/go/factory/recipes/consumer"
	"github.com/urfave/cli/v3"
)

// InvokeActionCommand invokes an action on a thing
func InvokeActionCommand(r **corecipe.ConsumerRecipe) *cli.Command {

	return &cli.Command{
		Name:      "action",
		Usage:     "Invoke an action on a thing",
		ArgsUsage: "<thingID> <actionName> [<input>]",
		Category:  "action",
		Flags:     []cli.Flag{},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			var input string
			if cmd.NArg() < 2 {
				cli.ShowSubcommandHelp(cmd)
				err := fmt.Errorf("missing parameters")
				return err
			}
			thingID := cmd.Args().Get(0)
			actionName := cmd.Args().Get(1)
			if cmd.NArg() > 2 {
				input = cmd.Args().Get(2)
			}
			err := HandleInvokeAction(*r, thingID, actionName, input)
			return err
		},
	}
}

// invoke an action on device
func HandleInvokeAction(co api.IConsumer, thingID, actionName, input string) error {
	var output any
	err := co.InvokeAction(thingID, actionName, input, &output)
	if err != nil {
		fmt.Printf("Action Failed: %s", err.Error())
	} else {
		fmt.Printf("Action successful")
	}
	return err
}
