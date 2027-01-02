package certs

import (
	"context"
	"fmt"
	"path"

	"github.com/hiveot/hivekit/go/api"
	certs_client "github.com/hiveot/hivekit/go/cells/certs/client"
	consumer_recipe "github.com/hiveot/hivekit/go/factory/recipes/consumer"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/urfave/cli/v3"
)

// CreateClientCertCommand create a client certificate for user authentication.
// This requires the Certs service to be reachable.
//
//	hubcli ccc <clientID>
func CreateClientCertCommand(r **consumer_recipe.ConsumerRecipe) *cli.Command {
	// var validityDays = 365 * 5

	return &cli.Command{
		Name:      "ccc",
		Usage:     "Create client certificate for existing client",
		Category:  "certs",
		Flags:     []cli.Flag{},
		ArgsUsage: "<clientID>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.NArg() != 1 {
				cli.ShowSubcommandHelp(cmd)
				return fmt.Errorf("unexpected clientID '%s'", cmd.Args().First())
			}
			clientID := cmd.Args().First()
			err := HandleCreateClientCert((*r), clientID)
			return err
		},
	}
}

// HandleCreateClientCert requests a client certificate from the certs service.
func HandleCreateClientCert(r *consumer_recipe.ConsumerRecipe, clientID string) error {
	env := r.GetEnv()
	certPath := path.Join(env.CertsDir, clientID+api.DefaultCertFileSuffix)

	keyPath := path.Join(env.CertsDir, clientID+api.DefaultKeyFileSuffix)
	privKey, err := utils.LoadCreateKeyPair(keyPath, utils.KeyTypeED25519)

	// the certsservice creates the CA cert and key on start
	cl := certs_client.NewCertsClient("", r.Consumer)
	x509Cert, err := cl.CreateClientCert(clientID, 0, privKey.Public())
	if err != nil {
		return err
	}
	utils.SaveX509Cert(x509Cert, certPath)

	fmt.Printf("The certificate for '%s' is saved in '%s'\n", clientID, certPath)

	return err
}
