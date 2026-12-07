package directorycli

import (
	"context"
	"fmt"
	"strings"

	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/directory"
	consumer_recipe "github.com/hiveot/hivekit/go/factory/recipes/consumer"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/urfave/cli/v3"
)

func DirectoryListCommand(r **consumer_recipe.ConsumerRecipe) *cli.Command {
	var verbose = false
	return &cli.Command{
		Name:      "ld",
		Category:  "directory",
		Usage:     "List directory of Things",
		ArgsUsage: "[<thingID>]",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "raw",
				Usage:       "raw, display raw json",
				Value:       false,
				Destination: &verbose,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			dirClient := (*r).GetDirectory()
			co := (*r).Consumer
			var err = fmt.Errorf("expected 0 or 1 parameters")
			if cmd.NArg() == 0 {
				err = HandleListDirectory(dirClient)
			} else if cmd.NArg() == 1 {
				thingID := cmd.Args().First()
				if !verbose {
					err = HandleShowTD(dirClient, co, thingID)
				} else {
					err = HandleShowTDRaw(dirClient, thingID)
				}
			} else {
				cli.ShowSubcommandHelp(cmd)
			}
			return err
		},
	}
}

// HandleListDirectory lists the directory content
func HandleListDirectory(dirClient directory.IDirectoryClient) (err error) {
	// todo: iterate with offset and limit

	tdList, cacheOnly := dirClient.RetrieveAllThings(0, 300)
	wot.SortThingsByID(tdList)
	if cacheOnly {
		fmt.Printf("Directory server not reachable. Using cache only\n")
	}

	fmt.Printf("Thing ID                            Title                                 @type                                #props  #events #actions   Modified         \n")
	fmt.Printf("----------------------------------  ------------------------------------  -----------------------------------  ------  ------- --------   -----------------------------\n")
	for _, tdoc := range tdList {
		var updatedStr = ""
		if tdoc.Modified != "" {
			//updatedStr = utils.DecodeAsDatetime(tdDoc.Modified)
			updatedStr = utils.FormatDateTime(tdoc.Modified)
		} else if tdoc.Created != "" {
			//updatedStr = utils.DecodeAsDatetime(tdDoc.Created)
			updatedStr = utils.FormatDateTime(tdoc.Created)
		}
		typeString := strings.Join(tdoc.GetAtTypes(), ", ")

		fmt.Printf("%-35s %-37.37s %-35.35s %7d  %7d  %7d   %-30s\n",
			tdoc.ID,
			tdoc.Title,
			typeString,
			len(tdoc.Properties),
			len(tdoc.Events),
			len(tdoc.Actions),
			updatedStr,
		)
	}
	fmt.Println()
	return nil
}
