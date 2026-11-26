package directorycli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/consumer"
	"github.com/hiveot/hivekit/go/cells/directory"
	consumer_recipe "github.com/hiveot/hivekit/go/factory/recipes/consumer"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/urfave/cli/v3"
)

func DirectoryShowTDCommand(r **consumer_recipe.ConsumerRecipe) *cli.Command {
	var raw = false
	return &cli.Command{
		Name:      "td",
		Category:  "directory",
		Usage:     "Show the TD document of a Thing",
		ArgsUsage: "<thingID> [-raw]",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "raw",
				Usage:       "raw, display raw json",
				Value:       false,
				Destination: &raw,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			dirClient := (*r).GetDirectory()
			co := (*r).Consumer
			var err = fmt.Errorf("Expected a ThingID parameter")
			if cmd.NArg() == 1 {
				thingID := cmd.Args().First()
				if !raw {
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

// HandleListThing lists details of a Thing in the directory
func HandleShowTD(dirClient directory.IDirectoryClient, co *consumer.Consumer, thingID string) error {

	tdDoc, err := dirClient.RetrieveThing(thingID)
	if err != nil {
		return err
	}
	propValueMap, err := co.ReadAllProperties(thingID)

	if err != nil {
		slog.Error("Unable to read directory:", "err", err)
	}
	fmt.Printf("%sTD of %s    %s\n", utils.COBlue, thingID, utils.COReset)
	fmt.Printf(" title:       %s\n", tdDoc.Title)
	fmt.Printf(" description: %s\n", tdDoc.Description)
	fmt.Printf(" @type:       %s\n", tdDoc.AtType)
	fmt.Printf(" modified:    %s\n", utils.FormatDateTime(tdDoc.Modified))
	fmt.Println("")

	fmt.Println(utils.COGreen + "Attributes:")
	formatStr := " %-30.30s %-30.30s %s%-30.30s%s %-.80s\n"

	fmt.Printf(formatStr, "ID", "Title", "", "Value", "", "Description")
	fmt.Printf(formatStr, "--", "-----", "", "-----", "", "-----------"+utils.COReset)
	keys := utils.OrderedMapKeys(tdDoc.Properties)
	for _, key := range keys {
		prop, found := tdDoc.Properties[key]
		if found && prop.ReadOnly {
			valueStr := propValueMap[key].ToString(29)
			fmt.Printf(formatStr,
				key,
				prop.Title, utils.COGreen,
				valueStr, utils.COReset,
				prop.Description)
		}
	}
	fmt.Println()
	fmt.Println(utils.COCyan + "Configuration:")
	formatStr = " %-30.30s %-30.30s %-12.12s %s%-17.17s%s %-.80s\n"
	fmt.Printf(formatStr, "ID", "Title", "DataType", "", "Value", "", "Description")
	fmt.Printf(formatStr, "--", "-----", "--------", "", "-----", "", "-----------"+utils.COReset)
	for _, key := range keys {
		prop, found := tdDoc.Properties[key]
		if found && !prop.ReadOnly {
			valueStr := propValueMap[key].ToString(15)
			fmt.Printf(formatStr,
				key, prop.Title, prop.Type, utils.COCyan, valueStr, utils.COReset, prop.Description)
		}
	}

	fmt.Println(utils.COYellow + "\nEvents:")
	formatStr = " %-30.30s %-30.30s %-12.12v %s%-17.17s%s %.80s\n"
	fmt.Printf(formatStr, "ID", "Title", "DataType", "", "Value", "", "Description")
	fmt.Printf(formatStr, "--", "-----", "--------", "", "-----", "", "-----------"+utils.COReset)
	eventValueMap, err := co.ReadAllEvents(thingID)
	keys = utils.OrderedMapKeys(tdDoc.Events)
	for _, key := range keys {
		ev := tdDoc.Events[key]
		dataType := "(n/a)"
		if ev.Data.Type != "" {
			dataType = ev.Data.Type
		}
		valueStr := eventValueMap[key].ToString(15)
		if ev.Data.Type != "" {
			//initialValue = ev.Data.InitialValue
		}
		fmt.Printf(formatStr,
			key, ev.Title, dataType, utils.COYellow, valueStr, utils.COReset, ev.Description)
	}

	fmt.Println(utils.CORed + "\nActions:")
	formatStr = " %-30.30s %-30.30s %-12.12s %s%-17.17s%s %.80s\n"
	fmt.Printf(formatStr, "ID", "Title", "DataType", "", "Input", "", "Description")
	fmt.Printf(formatStr, "--", "-----", "--------", "", "-----", "", "-----------"+utils.COReset)
	actionValueMap, err := co.QueryAllActions(thingID)
	keys = utils.OrderedMapKeys(tdDoc.Actions)
	for _, key := range keys {
		action := tdDoc.Actions[key]
		dataType := "(n/a)"
		actionResp := actionValueMap[key]
		valueStr := utils.DecodeAsString(actionResp.Input, 15)
		if action.Input != nil {
			dataType = action.Input.Type
			//initialValue = action.Input.InitialValue
		}
		fmt.Printf(formatStr,
			key, action.Title, dataType, utils.CORed, valueStr, utils.COReset, action.Description)
	}
	fmt.Println()
	return err
}

// HandleShowTDRaw lists a Thing full Json TD
func HandleShowTDRaw(dirClient directory.IDirectoryClient, thingID string) error {
	tdoc, err := dirClient.RetrieveThing(thingID)

	if err != nil {
		return err
	}
	var buf bytes.Buffer
	tdJSON := wot.MarshalTD(tdoc)
	_ = json.Indent(&buf, []byte(tdJSON), "", "\t")
	fmt.Printf("%s\n", buf.Bytes())
	return err
}
