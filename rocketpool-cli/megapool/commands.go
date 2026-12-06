package megapool

import (
	"context"

	"github.com/ethereum/go-ethereum/common"
	"github.com/urfave/cli/v3"

	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
)

// Register commands
func RegisterCommands(app *cli.Command, name string, aliases []string) {
	app.Commands = append(app.Commands, &cli.Command{
		Name:    name,
		Aliases: aliases,
		Usage:   "Manage the node's megapool",
		Commands: []*cli.Command{
			{
				Name:      "deploy",
				Usage:     "Deploy the node's megapool",
				UsageText: "rocketpool megapool deploy",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm the deployment",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}
					return deployMegapool(c.Bool("yes"))
				},
			},
			{
				Name:      "deposit",
				Aliases:   []string{"d"},
				Usage:     "Make a deposit and create a new validator on the megapool. Optionally specify count to make multiple deposits.",
				UsageText: "rocketpool megapool deposit [options]",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm deposit",
					},
					&cli.Int64Flag{
						Name:    "express-tickets",
						Aliases: []string{"e"},
						Usage:   "Number of express tickets to use",
						Value:   -1,
					},
					&cli.Uint64Flag{
						Name:    "count",
						Aliases: []string{"c"},
						Usage:   "Number of deposits to make",
						Value:   0,
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					// Run
					return nodeMegapoolDeposit(c.Uint64("count"), c.Int64("express-tickets"), c.Bool("yes"))

				},
			},
			{
				Name:      "status",
				Aliases:   []string{"s"},
				Usage:     "Get the node's megapool status",
				UsageText: "rocketpool megapool status",
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					// Run
					return getStatus()

				},
			},
			{
				Name:      "validators",
				Aliases:   []string{"v"},
				Usage:     "Get a list of the megapool's validators",
				UsageText: "rocketpool megapool validators",
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					// Run
					return getValidatorStatus()

				},
			},
			{
				Name:      "repay-debt",
				Aliases:   []string{"r"},
				Usage:     "Repay megapool debt",
				UsageText: "rocketpool megapool repay-debt",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm the action",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					// Run
					return repayDebt(c.Bool("yes"))
				},
			},
			{
				Name:      "reduce-bond",
				Aliases:   []string{"e"},
				Usage:     "Reduce the megapool bond",
				UsageText: "rocketpool megapool reduce-bond",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm the action",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					// Run
					return reduceBond(c.Bool("yes"))
				},
			},
			{
				Name:      "claim",
				Aliases:   []string{"c"},
				Usage:     "Claim any megapool rewards that were distributed but not yet claimed",
				UsageText: "rocketpool megapool claim",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm the action",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					// Run
					return claim(c.Bool("yes"))
				},
			},
			{
				Name:      "stake",
				Aliases:   []string{"k"},
				Usage:     "Stake a megapool validator",
				UsageText: "rocketpool megapool stake",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm the action",
					},
					&cli.Uint64Flag{
						Name:  "validator-id",
						Usage: "The validator id to stake",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					var validatorId uint64
					if !c.IsSet("validator-id") {
						var err error
						var found bool
						validatorId, found, err = getStakableValidator()
						if err != nil {
							return err
						}
						if !found {
							return nil
						}
					} else {
						validatorId = c.Uint64("validator-id")
					}

					// Run
					return stake(validatorId, c.Bool("yes"))
				},
			},
			{
				Name:      "exit-queue",
				Aliases:   []string{"x"},
				Usage:     "Exit the megapool queue",
				UsageText: "rocketpool megapool exit-queue",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "yes",
						Usage: "Automatically confirm the action",
					},
					&cli.StringFlag{
						Name:  "validator-id",
						Usage: "The validator id to exit",
					},
					&cli.BoolFlag{
						Name:  "express",
						Usage: "Exit the validator from the express queue",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					// Run
					return exitQueue(c.String("validator-id"), c.Bool("yes"))
				},
			},
			{
				Name:      "dissolve-validator",
				Aliases:   []string{"i"},
				Usage:     "Dissolve a megapool validator",
				UsageText: "rocketpool megapool dissolve-validator",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "yes",
						Usage: "Automatically confirm the action",
					},
					&cli.Uint64Flag{
						Name:  "validator-id",
						Usage: "The validator id to exit",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					var validatorId uint64
					if !c.IsSet("validator-id") {
						var err error
						var found bool
						validatorId, found, err = getDissolvableValidator()
						if err != nil {
							return err
						}
						if !found {
							return nil
						}
					} else {
						validatorId = c.Uint64("validator-id")
					}

					// Run
					return dissolveValidator(validatorId, c.Bool("yes"))
				},
			},
			{
				Name:        "exit-deficit",
				Usage:       "Force exits from another operator's megapool when its deficit permits (Saturn 2 only)",
				UsageText:   "rocketpool megapool exit-deficit megapool-address [options]",
				Description: "Exits validators on another operator's megapool while its deficit still permits a permissionless exit. Exits the fewest validators that bring the deficit under the exit threshold when possible, and otherwise exits every eligible validator. Your node pays transaction gas and the EIP-7002 exit fees.",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm the exits and fees",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 1); err != nil {
						return err
					}
					address, err := cliutils.ValidateAddress("megapool address", c.Args().Get(0))
					if err != nil {
						return err
					}

					// Run
					return exitDeficit(address, c.Bool("yes"))
				},
			},
			{
				Name:      "exit-validator",
				Aliases:   []string{"t"},
				Usage:     "Request to exit one or more megapool validators",
				UsageText: "rocketpool megapool exit-validator",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "yes",
						Usage: "Automatically confirm the action",
					},
					&cli.StringFlag{
						Name:  "validator-id",
						Usage: "A validator id, or a comma-separated list of validator ids, to exit",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					var validatorIds []uint64
					if !c.IsSet("validator-id") {
						var found bool
						var err error
						validatorIds, found, err = getExitableValidators()
						if err != nil {
							return err
						}
						if !found {
							return nil
						}
					} else {
						var err error
						validatorIds, err = parseValidatorIDList(c.String("validator-id"))
						if err != nil {
							return err
						}
					}

					// Run
					return exitValidator(validatorIds, c.Bool("yes"))
				},
			},
			{
				Name:      "notify-validator-exit",
				Aliases:   []string{"n"},
				Usage:     "Notify that one or more validator exits are in progress",
				UsageText: "rocketpool megapool notify-validator-exit",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "yes",
						Usage: "Automatically confirm the action",
					},
					&cli.StringFlag{
						Name:  "validator-id",
						Usage: "A validator id, or a comma-separated list of validator ids, to notify",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					var validatorIds []uint64
					if !c.IsSet("validator-id") {
						var found bool
						var err error
						validatorIds, found, err = getExitedValidators()
						if err != nil {
							return err
						}
						if !found {
							return nil
						}
					} else {
						var err error
						validatorIds, err = parseValidatorIDList(c.String("validator-id"))
						if err != nil {
							return err
						}
					}

					// Run
					return notifyValidatorExit(validatorIds, c.Bool("yes"))
				},
			},
			{
				Name:      "notify-final-balance",
				Aliases:   []string{"f"},
				Usage:     "Notify that one or more validator exits have completed and the final balances have been withdrawn",
				UsageText: "rocketpool megapool notify-final-balance",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "yes",
						Usage: "Automatically confirm the action",
					},
					&cli.BoolFlag{
						Name:  "no-send, n",
						Usage: "Sign the transactions and print them without submitting",
					},
					&cli.StringFlag{
						Name:  "validator-id",
						Usage: "A validator id, or a comma-separated list of validator ids, to notify",
					},
					&cli.Uint64Flag{
						Name:  "slot",
						Usage: "The withdrawal slot to use for every validator in the list",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					var targets []finalBalanceTarget
					if !c.IsSet("validator-id") {
						var found bool
						var err error
						targets, found, err = getNotifiableValidators()
						if err != nil {
							return err
						}
						if !found {
							return nil
						}
					} else {
						ids, err := parseValidatorIDList(c.String("validator-id"))
						if err != nil {
							return err
						}
						targets = make([]finalBalanceTarget, len(ids))
						for i, id := range ids {
							targets[i] = finalBalanceTarget{id: id}
						}
					}

					// Run
					return notifyFinalBalance(targets, c.Uint64("slot"), c.Bool("yes"), c.Bool("no-send"))
				},
			},
			{
				Name:      "distribute",
				Aliases:   []string{"b"},
				Usage:     "Distribute any accrued execution layer rewards sent to this megapool",
				UsageText: "rocketpool megapool distribute",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "yes",
						Usage: "Automatically confirm the action",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					// Validate args
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					// Run
					return distribute(c.Bool("yes"))
				},
			},
			{
				Name:      "delegate-upgrade",
				Aliases:   []string{"u"},
				Usage:     "Upgrade a megapool's delegate contract to the latest version",
				UsageText: "rocketpool megapool delegate-upgrade [options]",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm the action",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}
					return delegateUpgradeMegapool(c.Bool("yes"))
				},
			},
			{
				Name:        "verify-performance",
				Aliases:     []string{"vp"},
				Usage:       "Verify the RPIP-73 target-vote attestation performance of one or more megapool validators over a range of epochs.",
				UsageText:   "rocketpool megapool verify-performance validator-ids [options]",
				Description: "validator-ids is either a single validator id, a comma-separated list of validator ids, or 'all' to check every validator on the megapool. Eligible results are offered as challenges, grouped into lists of at most 32 validators sharing missed epochs.",
				Flags: []cli.Flag{
					&cli.Uint64Flag{
						Name:    "start-epoch",
						Aliases: []string{"s"},
						Usage:   "The first epoch in the inclusive performance period.",
					},
					&cli.Uint64Flag{
						Name:    "epochs",
						Aliases: []string{"e"},
						Usage:   "Number of epochs to inspect starting at --start-epoch. Defaults to the pDAO performance_period setting.",
					},
					&cli.StringFlag{
						Name:    "megapool",
						Aliases: []string{"M"},
						Usage:   "The megapool address to inspect. Defaults to the current node's megapool when omitted.",
					},
					&cli.BoolFlag{
						Name:    "yes",
						Aliases: []string{"y"},
						Usage:   "Automatically confirm verification prompts and eligible challenge transactions that lock staked RPL.",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					if err := cliutils.ValidateArgCount(c, 1); err != nil {
						return err
					}
					targets := c.Args().Get(0)
					if err := validateMegapoolTargets(targets); err != nil {
						return err
					}

					var megapoolAddr common.Address
					if c.IsSet("megapool") {
						var err error
						megapoolAddr, err = cliutils.ValidateAddress("megapool", c.String("megapool"))
						if err != nil {
							return err
						}
					}

					return verifyMegapoolPerformance(
						megapoolAddr,
						targets,
						c.Uint64("start-epoch"),
						c.Uint64("epochs"),
						c.Bool("yes"),
					)
				},
			},
			{
				Name:      "set-use-latest-delegate",
				Aliases:   []string{"l"},
				Usage:     "Set the megapool to always use the latest delegate",
				UsageText: "rocketpool megapool set-use-latest-delegate",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "use-latest-delegate",
						Usage: "Enable (true) or disable (false) automatic using the latest delegate; omit to be prompted based on the current setting",
					},
					&cli.BoolFlag{
						Name:  "yes",
						Usage: "Automatically confirm the action",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {

					if err := cliutils.ValidateArgCount(c, 0); err != nil {
						return err
					}

					var useLatest *bool
					if c.IsSet("use-latest-delegate") {
						val := c.Bool("use-latest-delegate")
						useLatest = &val
					}

					return setUseLatestDelegateMegapool(useLatest, c.Bool("yes"))
				},
			},
		},
	})
}
