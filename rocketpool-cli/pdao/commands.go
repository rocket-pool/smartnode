package pdao

import (
	"context"

	"github.com/urfave/cli/v3"

	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
)

const (
	boolUsage             string = "specify 'true', 'false', 'yes', or 'no'"
	floatEthUsage         string = "specify an amount of ETH (e.g., '16.0')"
	floatRplUsage         string = "specify an amount of RPL (e.g., '16.0')"
	blockCountUsage       string = "specify a number, in blocks (e.g., '40000')"
	percentUsage          string = "specify a percentage between 0 and 1 (e.g., '0.51' for 51%)"
	unboundedPercentUsage string = "specify a percentage that can go over 100% (e.g., '1.5' for 150%)"
	uintUsage             string = "specify an integer (e.g., '50')"
	floatMultiplierUsage  string = "specify a multiplier (e.g., '1.5')"
	epochCountUsage       string = "specify a number, in epochs (eg., '100')"
	hourCountUsage        string = "specify a number, in hours (e.g., '72')"
	durationUsage         string = "specify a duration using hours, minutes, and seconds (e.g., '20m' or '72h0m0s')"
	addressListUsage      string = "specify a list of one or more addresses separated by commas (e.g., '0x1a2b3c4d5e6f7890abcdef1234567890abcdef12,0xabcdefabcdefabcdefabcdefabcdefabcdefabcd')"
)

// Register commands
func RegisterCommands(app *cli.Command, name string, aliases []string) {
	app.Commands = append(app.Commands, &cli.Command{
		Name:    name,
		Aliases: aliases,
		Usage:   "Manage the Rocket Pool Protocol DAO",
		Commands: []*cli.Command{

			{
				Name:      "status",
				Aliases:   []string{"s"},
				Usage:     "Get the pdao status",
				UsageText: "rocketpool pdao status",
				Action: func(ctx context.Context, c *cli.Command) error {

					// Run
					return getStatus()

				},
			},

			{
				Name:      "settings",
				Aliases:   []string{"st"},
				Usage:     "Show all of the current Protocol DAO settings and values",
				UsageText: "rocketpool pdao settings",
				Action: func(ctx context.Context, c *cli.Command) error {

					// Run
					return getSettings()

				},
			},

			{
				Name:      "rewards-percentages",
				Aliases:   []string{"rp"},
				Usage:     "View the RPL rewards allocation percentages for node operators, the Oracle DAO, and the Protocol DAO",
				UsageText: "rocketpool pdao rewards-percentages",
				Action: func(ctx context.Context, c *cli.Command) error {

					// Run
					return getRewardsPercentages()

				},
			},
			{
				Name:      "set-signalling-address",
				Aliases:   []string{"ssa"},
				Usage:     "Set the address you want to use to represent your node on off-chain voting platforms",
				UsageText: "rocketpool pdao set-signalling-address signalling-address signature",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm all interactive questions",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 2); err != nil {
						return err
					}
					signallingAddress, err := cliutils.ValidateAddress("signalling-address", c.Args().Get(0))
					if err != nil {
						return err
					}
					signature, err := cliutils.ValidateSignature("signature", c.Args().Get(1))
					if err != nil {
						return err
					}

					// Run
					return setSignallingAddress(signallingAddress, signature, c.Bool("yes"))

				},
			},

			{
				Name:      "clear-signalling-address",
				Aliases:   []string{"csa"},
				Usage:     "Clear the node's signalling address",
				UsageText: "rocketpool pdao clear-signalling-address signalling-address signature",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm all interactive questions",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					// Run
					return clearSignallingAddress(c.Bool("yes"))

				},
			},

			{
				Name:      "set-voting-delegate",
				Aliases:   []string{"svd"},
				Usage:     "Set the address you want to use when voting on Rocket Pool on-chain governance proposals, or the address you want to delegate your voting power to.",
				UsageText: "rocketpool pdao set-voting-delegate address",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm delegate setting",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 1); err != nil {
						return err
					}
					delegate := c.Args().Get(0)
					// Run
					return pdaoSetVotingDelegate(delegate, c.Bool("yes"))

				},
			},

			{
				Name:      "claim-bonds",
				Aliases:   []string{"cb"},
				Usage:     "Unlock any bonded RPL you have for a proposal or set of challenges, and claim any bond rewards for defending or defeating the proposal",
				UsageText: "rocketpool pdao proposals claim-bonds proposal-id indices",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "proposal",
						Aliases: []string{"p"},
						Usage:   "The ID of the proposal to claim bonds from (or 'all')",
					},
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm all interactive questions",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					// Run
					return claimBonds(c.String("proposal"), c.Bool("yes"))

				},
			},

			{
				Name:    "propose",
				Aliases: []string{"p"},
				Usage:   "Make a Protocol DAO proposal",
				Commands: []*cli.Command{

					{
						Name:      "rewards-percentages",
						Aliases:   []string{"rp"},
						Usage:     "Propose updating the RPL rewards allocation percentages for node operators, the Oracle DAO, and the Protocol DAO",
						UsageText: "rocketpool pdao propose rewards-percentages",
						Flags: []cli.Flag{
							&cli.BoolFlag{
								Name:  "raw",
								Usage: "Add this flag if you want to use 18-decimal-fixed-point-integer (wei) values instead of floating point percentages",
							},
							&cli.BoolFlag{
								Name:    "yes",
								Aliases: []string{"y"},
								Usage:   "Automatically confirm all interactive questions",
							},
							&cli.StringFlag{
								Name:    "node",
								Aliases: []string{"n"},
								Usage:   "The node operator's rewards allocation (a percentage from 0 to 1 if '--raw' is not set)",
							},
							&cli.StringFlag{
								Name:    "odao",
								Aliases: []string{"o"},
								Usage:   "The Oracle DAO's rewards allocation (a percentage from 0 to 1 if '--raw' is not set)",
							},
							&cli.StringFlag{
								Name:    "pdao",
								Aliases: []string{"p"},
								Usage:   "The Protocol DAO's rewards allocation (a percentage from 0 to 1 if '--raw' is not set)",
							},
						},
						Action: func(ctx context.Context, c *cli.Command) error {

							// Validate args
							if err := cliutils.ValidateArgCount(c, 0); err != nil {
								return err
							}

							// Run
							return proposeRewardsPercentages(c.Bool("raw"), c.String("node"), c.String("odao"), c.String("pdao"), c.Bool("yes"))

						},
					},

					{
						Name:      "one-time-spend",
						Aliases:   []string{"ots"},
						Usage:     "Propose a one-time spend of the Protocol DAO's treasury",
						UsageText: "rocketpool pdao propose one-time-spend",
						Flags: []cli.Flag{
							&cli.BoolFlag{
								Name:  "raw",
								Usage: "Add this flag if you want to use 18-decimal-fixed-point-integer (wei) values instead of floating point ETH amounts",
							},
							&cli.BoolFlag{
								Name:    "yes",
								Aliases: []string{"y"},
								Usage:   "Automatically confirm all interactive questions",
							},
							&cli.StringFlag{
								Name:    "invoice-id",
								Aliases: []string{"i"},
								Usage:   "The invoice ID / number for this spend",
							},
							&cli.StringFlag{
								Name:    "recipient",
								Aliases: []string{"r"},
								Usage:   "The recipient of the spend",
							},
							&cli.StringFlag{
								Name:    "amount",
								Aliases: []string{"a"},
								Usage:   "The amount of RPL to send",
							},
							&cli.StringFlag{
								Name:    "custom-message",
								Aliases: []string{"m"},
								Usage:   "A custom message for the proposal",
							},
						},
						Action: func(ctx context.Context, c *cli.Command) error {

							// Validate args
							if err := cliutils.ValidateArgCount(c, 0); err != nil {
								return err
							}

							// Run
							return proposeOneTimeSpend(c.String("invoice-id"), c.String("recipient"), c.String("amount"), c.String("custom-message"), c.Bool("raw"), c.Bool("yes"))

						},
					},

					{
						Name:      "recurring-spend",
						Aliases:   []string{"rs"},
						Usage:     "Propose a recurring spend of the Protocol DAO's treasury",
						UsageText: "rocketpool pdao propose recurring-spend",
						Flags: []cli.Flag{
							&cli.BoolFlag{
								Name:  "raw",
								Usage: "Add this flag if you want to use 18-decimal-fixed-point-integer (wei) values instead of floating point ETH amounts",
							},
							&cli.BoolFlag{
								Name:    "yes",
								Aliases: []string{"y"},
								Usage:   "Automatically confirm all interactive questions",
							},
							&cli.StringFlag{
								Name:    "contract-name",
								Aliases: []string{"c"},
								Usage:   "The name of the recurring spend's contract / invoice (alternatively, the name of the recipient)",
							},
							&cli.StringFlag{
								Name:    "recipient",
								Aliases: []string{"r"},
								Usage:   "The recipient of the spend",
							},
							&cli.StringFlag{
								Name:    "amount-per-period",
								Aliases: []string{"a"},
								Usage:   "The amount of RPL to send",
							},
							&cli.Uint64Flag{
								Name:    "start-time",
								Aliases: []string{"s"},
								Usage:   "The start time of the first payment period (Unix timestamp)",
							},
							&cli.StringFlag{
								Name:    "period-length",
								Aliases: []string{"l"},
								Usage:   "The length of time between each payment, in hours / minutes / seconds (e.g., 168h0m0s)",
							},
							&cli.Uint64Flag{
								Name:    "number-of-periods",
								Aliases: []string{"n"},
								Usage:   "The total number of payment periods for the spend",
							},
							&cli.StringFlag{
								Name:    "custom-message",
								Aliases: []string{"m"},
								Usage:   "A custom message for the proposal",
							},
						},
						Action: func(ctx context.Context, c *cli.Command) error {

							// Validate args
							if err := cliutils.ValidateArgCount(c, 0); err != nil {
								return err
							}

							// Run
							return proposeRecurringSpend(
								c.Bool("raw"),
								c.String("contract-name"),
								c.String("recipient"),
								c.String("amount-per-period"),
								c.Uint64("start-time"),
								c.String("period-length"),
								c.Uint64("number-of-periods"),
								c.String("custom-message"), c.Bool("yes"))

						},
					},

					{
						Name:      "recurring-spend-update",
						Aliases:   []string{"rsu"},
						Usage:     "Propose an update to an existing recurring spend plan",
						UsageText: "rocketpool pdao propose recurring-spend-update",
						Flags: []cli.Flag{
							&cli.BoolFlag{
								Name:  "raw",
								Usage: "Add this flag if you want to use 18-decimal-fixed-point-integer (wei) values instead of floating point ETH amounts",
							},
							&cli.BoolFlag{
								Name:    "yes",
								Aliases: []string{"y"},
								Usage:   "Automatically confirm all interactive questions",
							},
							&cli.StringFlag{
								Name:    "contract-name",
								Aliases: []string{"c"},
								Usage:   "The name of the recurring spend's contract / invoice (alternatively, the name of the recipient)",
							},
							&cli.StringFlag{
								Name:    "recipient",
								Aliases: []string{"r"},
								Usage:   "The recipient of the spend",
							},
							&cli.StringFlag{
								Name:    "amount-per-period",
								Aliases: []string{"a"},
								Usage:   "The amount of RPL to send",
							},
							&cli.StringFlag{
								Name:    "period-length",
								Aliases: []string{"l"},
								Usage:   "The length of time between each payment, in hours / minutes / seconds (e.g., 168h0m0s)",
							},
							&cli.Uint64Flag{
								Name:    "number-of-periods",
								Aliases: []string{"n"},
								Usage:   "The total number of payment periods for the spend",
							},
							&cli.StringFlag{
								Name:    "custom-message",
								Aliases: []string{"m"},
								Usage:   "A custom message for the proposal",
							},
						},
						Action: func(ctx context.Context, c *cli.Command) error {

							// Validate args
							if err := cliutils.ValidateArgCount(c, 0); err != nil {
								return err
							}

							// Run
							return proposeRecurringSpendUpdate(
								c.Bool("raw"),
								c.String("contract-name"),
								c.String("recipient"),
								c.String("amount-per-period"),
								c.String("period-length"),
								c.Uint64("number-of-periods"),
								c.String("custom-message"),
								c.Bool("yes"),
							)
						},
					},

					{
						Name:    "security-council",
						Aliases: []string{"sc"},
						Usage:   "Modify the security council",
						Commands: []*cli.Command{

							{
								Name:      "invite",
								Aliases:   []string{"i"},
								Usage:     "Propose an invitation to the security council",
								UsageText: "rocketpool pdao propose security-council invite",
								Flags: []cli.Flag{
									&cli.BoolFlag{
										Name:    "yes",
										Aliases: []string{"y"},
										Usage:   "Automatically confirm all interactive questions",
									},
									&cli.StringFlag{
										Name:    "id",
										Aliases: []string{"i"},
										Usage:   "A descriptive ID of the entity being invited",
									},
									&cli.StringFlag{
										Name:    "address",
										Aliases: []string{"a"},
										Usage:   "The address of the entity being invited",
									},
								},
								Action: func(ctx context.Context, c *cli.Command) error {

									// Validate args
									if err := cliutils.ValidateArgCount(c, 0); err != nil {
										return err
									}

									// Run
									return proposeSecurityCouncilInvite(c.String("id"), c.String("address"), c.Bool("yes"))

								},
							},

							{
								Name:      "kick",
								Aliases:   []string{"k"},
								Usage:     "Propose kick a member from the security council",
								UsageText: "rocketpool pdao propose security-council kick",
								Flags: []cli.Flag{
									&cli.BoolFlag{
										Name:    "yes",
										Aliases: []string{"y"},
										Usage:   "Automatically confirm all interactive questions",
									},
									&cli.StringFlag{
										Name:    "addresses",
										Aliases: []string{"a"},
										Usage:   "One or more addresses of the entity(s) to kick, separated by commas",
									},
								},
								Action: func(ctx context.Context, c *cli.Command) error {

									// Validate args
									if err := cliutils.ValidateArgCount(c, 0); err != nil {
										return err
									}

									// Run
									return proposeSecurityCouncilKick(c.String("addresses"), c.Bool("yes"))

								},
							},

							{
								Name:      "replace",
								Aliases:   []string{"r"},
								Usage:     "Propose replacing an existing member of the security council with a new member",
								UsageText: "rocketpool pdao propose security-council replace",
								Flags: []cli.Flag{
									&cli.BoolFlag{
										Name:    "yes",
										Aliases: []string{"y"},
										Usage:   "Automatically confirm all interactive questions",
									},
									&cli.StringFlag{
										Name:    "existing-address",
										Aliases: []string{"e"},
										Usage:   "The address of the existing member",
									},
									&cli.StringFlag{
										Name:    "new-id",
										Aliases: []string{"ni"},
										Usage:   "A descriptive ID of the new entity to invite",
									},
									&cli.StringFlag{
										Name:    "new-address",
										Aliases: []string{"na"},
										Usage:   "The address of the new entity to invite",
									},
								},
								Action: func(ctx context.Context, c *cli.Command) error {

									// Validate args
									if err := cliutils.ValidateArgCount(c, 0); err != nil {
										return err
									}

									// Run
									return proposeSecurityCouncilReplace(c.String("existing-address"), c.String("new-id"), c.String("new-address"), c.Bool("yes"))

								},
							},
						},
					},

					{
						Name:     "setting",
						Aliases:  []string{"s"},
						Usage:    "Make a Protocol DAO setting proposal",
						Commands: createSettingCommands(),
					},

					{
						Name:      "submit-batch",
						Aliases:   []string{"sb"},
						Usage:     "Submit a single proposal that changes multiple Protocol DAO settings from a JSON file created with --to-json",
						UsageText: "rocketpool pdao propose submit-batch",
						Flags: []cli.Flag{
							&cli.BoolFlag{
								Name:    "yes",
								Aliases: []string{"y"},
								Usage:   "Automatically confirm all interactive questions",
							},
							&cli.StringFlag{
								Name:    "file",
								Aliases: []string{"f"},
								Usage:   "The JSON file of setting changes created with --to-json. If omitted, you will be prompted.",
							},
							&cli.StringFlag{
								Name:    "message",
								Aliases: []string{"m"},
								Usage:   "A custom proposal message (no blank spaces). If omitted, you will be prompted.",
							},
						},
						Action: func(ctx context.Context, c *cli.Command) error {

							// Validate args
							if err := cliutils.ValidateArgCount(c, 0); err != nil {
								return err
							}

							// Run
							return submitBatch(c.String("file"), c.String("message"), c.Bool("yes"))

						},
					},
				},
			},

			{
				Name:    "proposals",
				Aliases: []string{"o"},
				Usage:   "Manage Protocol DAO proposals",
				Commands: []*cli.Command{

					{
						Name:      "list",
						Aliases:   []string{"l"},
						Usage:     "List the Protocol DAO proposals",
						UsageText: "rocketpool pdao proposals list",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:    "states",
								Aliases: []string{"s"},
								Usage:   "Comma separated list of states to filter ('pending', 'active', 'succeeded', 'executed', 'cancelled', 'defeated', or 'expired')",
								Value:   "",
							},
						},
						Action: func(ctx context.Context, c *cli.Command) error {

							// Validate args
							if err := cliutils.ValidateArgCount(c, 0); err != nil {
								return err
							}

							// Run
							return getProposals(c.String("states"))

						},
					},

					{
						Name:      "details",
						Aliases:   []string{"d"},
						Usage:     "View proposal details",
						UsageText: "rocketpool pdao proposals details proposal-id",
						Action: func(ctx context.Context, c *cli.Command) error {

							// Validate args
							var err error
							if err = cliutils.ValidateArgCount(c, 1); err != nil {
								return err
							}
							id, err := cliutils.ValidateUint("proposal-id", c.Args().Get(0))
							if err != nil {
								return err
							}

							// Run
							return getProposal(id)

						},
					},

					{
						Name:      "vote",
						Aliases:   []string{"v"},
						Usage:     "Vote on a proposal",
						UsageText: "rocketpool pdao proposals vote",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:    "proposal",
								Aliases: []string{"p"},
								Usage:   "The ID of the proposal to vote on",
							},
							&cli.StringFlag{
								Name:    "vote-direction",
								Aliases: []string{"v"},
								Usage:   "How to vote ('abstain', 'for', 'against', 'veto')",
							},
							&cli.BoolFlag{
								Name:    "yes",
								Aliases: []string{"y"},
								Usage:   "Automatically confirm all interactive questions",
							},
						},
						Action: func(ctx context.Context, c *cli.Command) error {

							// Validate args
							if err := cliutils.ValidateArgCount(c, 0); err != nil {
								return err
							}

							// Run
							return voteOnProposal(c.String("proposal"), c.String("vote-direction"), c.Bool("yes"))

						},
					},
					{
						Name:      "execute",
						Aliases:   []string{"x"},
						Usage:     "Execute a proposal",
						UsageText: "rocketpool pdao proposals execute",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:    "proposal",
								Aliases: []string{"p"},
								Usage:   "The ID of the proposal to execute (or 'all')",
							},
							&cli.BoolFlag{
								Name:    "yes",
								Aliases: []string{"y"},
								Usage:   "Automatically confirm all interactive questions",
							},
						},
						Action: func(ctx context.Context, c *cli.Command) error {

							// Validate args
							if err := cliutils.ValidateArgCount(c, 0); err != nil {
								return err
							}

							// Validate flags
							if c.String("proposal") != "" && c.String("proposal") != "all" {
								if _, err := cliutils.ValidatePositiveUint("proposal ID", c.String("proposal")); err != nil {
									return err
								}
							}

							// Run
							return executeProposal(c.String("proposal"), c.Bool("yes"))

						},
					},

					{
						Name:      "defeat",
						Aliases:   []string{"t"},
						Usage:     "Defeat a proposal that still has a tree index in the 'Challenged' state after its challenge window has passed",
						UsageText: "rocketpool pdao proposals defeat proposal-id challenged-index",
						Flags: []cli.Flag{
							&cli.BoolFlag{
								Name:    "yes",
								Aliases: []string{"y"},
								Usage:   "Automatically confirm all interactive questions",
							},
						},
						Action: func(ctx context.Context, c *cli.Command) error {

							// Validate args
							if err := cliutils.ValidateArgCount(c, 2); err != nil {
								return err
							}
							proposalId, err := cliutils.ValidatePositiveUint("proposal-id", c.Args().Get(0))
							if err != nil {
								return err
							}
							index, err := cliutils.ValidatePositiveUint("challenged-index", c.Args().Get(1))
							if err != nil {
								return err
							}

							// Run
							return defeatProposal(proposalId, index, c.Bool("yes"))

						},
					},

					{
						Name:      "finalize",
						Aliases:   []string{"f"},
						Usage:     "Finalize a proposal that has been vetoed by burning the proposer's locked RPL bond",
						UsageText: "rocketpool pdao proposals finalize proposal-id",
						Flags: []cli.Flag{
							&cli.BoolFlag{
								Name:    "yes",
								Aliases: []string{"y"},
								Usage:   "Automatically confirm all interactive questions",
							},
						},
						Action: func(ctx context.Context, c *cli.Command) error {

							// Validate args
							if err := cliutils.ValidateArgCount(c, 1); err != nil {
								return err
							}
							proposalId, err := cliutils.ValidatePositiveUint("proposal-id", c.Args().Get(0))
							if err != nil {
								return err
							}

							// Run
							return finalizeProposal(proposalId, c.Bool("yes"))

						},
					},
				},
			},
		},
	})
}
