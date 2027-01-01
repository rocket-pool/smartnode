package pdao

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
)

// A group of settings which belong to the same contract
type settingGroup struct {
	name     string
	alias    string
	usage    string
	contract string
	settings []settingCommand
}

// A command to propose a new value for a setting
type settingCommand struct {
	name  string
	alias string
	path  string
	usage string // How to specify the value
	note  string // Added to the help text after the setting's path
	raw   bool   // Whether the value can be given in wei, using the --raw flag

	// Validates the value, and converts it to the form that's used in proposals
	parse func(c *cli.Command, value string) (string, error)

	// If this is set, it's used as it is and the other fields are ignored
	command *cli.Command
}

// The settings that can be changed with 'rocketpool pdao propose setting'
var settingGroups = []settingGroup{
	{"auction", "a", "Auction settings", protocol.AuctionSettingsContractName, []settingCommand{
		boolSetting("is-create-lot-enabled", "icle", protocol.CreateLotEnabledSettingPath),
		boolSetting("is-bid-on-lot-enabled", "ibole", protocol.BidOnLotEnabledSettingPath),
		amountSetting("lot-minimum-eth-value", "lminev", protocol.LotMinimumEthValueSettingPath, floatEthUsage),
		amountSetting("lot-maximum-eth-value", "lmaxev", protocol.LotMaximumEthValueSettingPath, floatEthUsage),
		durationSetting("lot-duration", "ld", protocol.LotDurationSettingPath),
		fractionSetting("lot-starting-price-ratio", "lspr", protocol.LotStartingPriceRatioSettingPath, percentUsage),
		fractionSetting("lot-reserve-price-ratio", "lrpr", protocol.LotReservePriceRatioSettingPath, percentUsage),
	}},
	{"deposit", "d", "Deposit pool settings", protocol.DepositSettingsContractName, []settingCommand{
		boolSetting("is-depositing-enabled", "ide", protocol.DepositEnabledSettingPath),
		boolSetting("are-deposit-assignments-enabled", "adae", protocol.AssignDepositsEnabledSettingPath),
		amountSetting("minimum-deposit", "md", protocol.MinimumDepositSettingPath, floatEthUsage),
		amountSetting("maximum-deposit-pool-size", "mdps", protocol.MaximumDepositPoolSizeSettingPath, floatEthUsage),
		uintSetting("maximum-assignments-per-deposit", "mapd", protocol.MaximumDepositAssignmentsSettingPath, uintUsage),
		uintSetting("maximum-socialised-assignments-per-deposit", "msapd", protocol.MaximumSocializedDepositAssignmentsSettingPath, uintUsage),
		fractionSetting("deposit-fee", "df", protocol.DepositFeeSettingPath, "specify a percentage between 0 and 0.01 (e.g., '0.001' for 0.10%)"),
		uintSetting("express-queue-rate", "eqr", protocol.ExpressQueueRatePath, uintUsage),
		uintSetting("express-queue-tickets-base-provision", "eqtbp", protocol.ExpressQueueTicketsBaseProvisionPath, uintUsage),
	}},
	{"minipool", "m", "Minipool settings", protocol.MinipoolSettingsContractName, []settingCommand{
		boolSetting("is-submit-withdrawable-enabled", "iswe", protocol.MinipoolSubmitWithdrawableEnabledSettingPath),
		durationSetting("launch-timeout", "lt", protocol.MinipoolLaunchTimeoutSettingPath),
		boolSetting("is-bond-reduction-enabled", "ibre", protocol.BondReductionEnabledSettingPath),
		uintSetting("max-count", "mc", protocol.MaximumMinipoolCountSettingPath, uintUsage),
		durationSetting("user-distribute-window-start", "udws", protocol.MinipoolUserDistributeWindowStartSettingPath),
		durationSetting("user-distribute-window-length", "udwl", protocol.MinipoolUserDistributeWindowLengthSettingPath),
	}},
	{"network", "ne", "Network settings", protocol.NetworkSettingsContractName, []settingCommand{
		fractionSetting("oracle-dao-consensus-threshold", "odct", protocol.NodeConsensusThresholdSettingPath, percentUsage),
		fractionSetting("node-penalty-threshold", "npt", protocol.NetworkPenaltyThresholdSettingPath, percentUsage),
		fractionSetting("per-penalty-rate", "ppr", protocol.NetworkPenaltyPerRateSettingPath, percentUsage),
		boolSetting("is-submit-balances-enabled", "isbe", protocol.SubmitBalancesEnabledSettingPath),
		durationSetting("submit-balances-frequency", "sbf", protocol.SubmitBalancesFrequencySettingPath),
		boolSetting("is-submit-prices-enabled", "ispe", protocol.SubmitPricesEnabledSettingPath),
		durationSetting("submit-prices-frequency", "spf", protocol.SubmitPricesFrequencySettingPath),
		fractionSetting("minimum-node-fee", "minnf", protocol.MinimumNodeFeeSettingPath, percentUsage),
		fractionSetting("target-node-fee", "tnf", protocol.TargetNodeFeeSettingPath, percentUsage),
		fractionSetting("maximum-node-fee", "maxnf", protocol.MaximumNodeFeeSettingPath, percentUsage),
		amountSetting("node-fee-demand-range", "nfdr", protocol.NodeFeeDemandRangeSettingPath, floatEthUsage),
		fractionSetting("target-reth-collateral-rate", "trcr", protocol.TargetRethCollateralRateSettingPath, percentUsage),
		boolSetting("is-submit-rewards-enabled", "isre", protocol.SubmitRewardsEnabledSettingPath),
		{command: allowListedControllersCommand},
		fractionSetting("node-commission-share", "ncs", protocol.NetworkNodeCommissionSharePath, percentUsage),
		fractionSetting("node-commission-share-council-adder", "ncsca", protocol.NetworkNodeCommissionShareSecurityCouncilAdderPath, percentUsage),
		fractionSetting("voter-share", "vs", protocol.NetworkVoterSharePath, percentUsage),
		fractionSetting("pdao-share", "ps", protocol.NetworkPDAOSharePath, percentUsage),
		fractionSetting("max-node-share-security-council-adder", "mns", protocol.NetworkMaxNodeShareSecurityCouncilAdderPath, percentUsage),
		fractionSetting("max-reth-balance-delta", "mrb", protocol.NetworkMaxRethBalanceDeltaPath, percentUsage),
		uintSetting("reth-deposit-delay", "rdd", protocol.NetworkRethDepositDelaySettingPath, blockCountUsage),
	}},
	{"node", "no", "Node settings", protocol.NodeSettingsContractName, []settingCommand{
		boolSetting("is-registration-enabled", "ire", protocol.NodeRegistrationEnabledSettingPath),
		boolSetting("is-smoothing-pool-registration-enabled", "ispre", protocol.SmoothingPoolRegistrationEnabledSettingPath),
		boolSetting("is-depositing-enabled", "ide", protocol.NodeDepositEnabledSettingPath),
		boolSetting("are-vacant-minipools-enabled", "avme", protocol.VacantMinipoolsEnabledSettingPath),
		amountSetting("minimum-legacy-staked-rpl", "mlsr", protocol.MinimumLegacyRplStakePath, unboundedPercentUsage),
		amountSetting("reduced-bond", "rb", protocol.ReducedBondSettingPath, floatEthUsage),
		durationSetting("node-unstaking-period", "nup", protocol.NodeUnstakingPeriodSettingPath),
		durationSetting("withdrawal-cooldown", "wc", protocol.NodeWithdrawalCooldownSettingPath),
		amountSetting("max-stake-for-voting-power", "msvp", protocol.MaximumStakeForVotingPowerSettingPath, unboundedPercentUsage),
	}},
	{"proposals", "p", "Proposal settings", protocol.ProposalsSettingsContractName, []settingCommand{
		durationSetting("vote-phase1-time", "vt1", protocol.VotePhase1TimeSettingPath),
		durationSetting("vote-phase2-time", "vt2", protocol.VotePhase2TimeSettingPath),
		durationSetting("vote-delay-time", "vdt", protocol.VoteDelayTimeSettingPath),
		durationSetting("execute-time", "et", protocol.ExecuteTimeSettingPath),
		amountSetting("proposal-bond", "pb", protocol.ProposalBondSettingPath, floatRplUsage),
		amountSetting("challenge-bond", "cb", protocol.ChallengeBondSettingPath, floatRplUsage),
		durationSetting("challenge-period", "cp", protocol.ChallengePeriodSettingPath),
		fractionSetting("quorum", "q", protocol.ProposalQuorumSettingPath, percentUsage),
		fractionSetting("veto-quorum", "vq", protocol.ProposalVetoQuorumSettingPath, percentUsage),
		uintSetting("max-block-age", "mba", protocol.ProposalMaxBlockAgeSettingPath, blockCountUsage),
	}},
	{"rewards", "r", "Rewards settings", protocol.RewardsSettingsContractName, []settingCommand{
		uintSetting("interval-periods", "ip", protocol.RewardsClaimIntervalPeriodsSettingPath, uintUsage).withNote(" - the rewards interval will consist of this number of price/balances submission periods"),
	}},
	{"security", "s", "Security council settings", protocol.SecuritySettingsContractName, []settingCommand{
		fractionSetting("members-quorum", "mq", protocol.SecurityMembersQuorumSettingPath, percentUsage),
		durationSetting("members-leave-time", "mlt", protocol.SecurityMembersLeaveTimeSettingPath),
		durationSetting("proposal-vote-time", "pvt", protocol.SecurityProposalVoteTimeSettingPath),
		durationSetting("proposal-execute-time", "pet", protocol.SecurityProposalExecuteTimeSettingPath),
		durationSetting("proposal-action-time", "pat", protocol.SecurityProposalActionTimeSettingPath),
		fractionSetting("upgrade-veto-quorum", "uvq", protocol.SecurityUpgradeVetoQuorumSettingPath, percentUsage),
		durationSetting("upgrade-delay", "ud", protocol.SecurityUpgradeDelaySettingPath),
	}},
	{"megapool", "g", "Megapool settings", protocol.MegapoolSettingsContractName, []settingCommand{
		durationSetting("time-before-dissolve", "tbd", protocol.MegapoolTimeBeforeDissolveSettingsPath),
		amountSetting("maximum-megapool-eth-penalty", "mmep", protocol.MegapoolMaximumMegapoolEthPenaltyPath, floatEthUsage),
		uintSetting("notify-threshold", "nt", protocol.MegapoolNotifyThresholdPath, epochCountUsage),
		amountSetting("late-notify-fine", "lnf", protocol.MegapoolLateNotifyFinePath, floatEthUsage),
		amountSetting("dissolve-penalty", "dp", protocol.MegapoolDissolvePenaltyPath, floatEthUsage).withoutRaw(),
		uintSetting("user-distribute-delay", "udd", protocol.MegapoolUserDistributeDelayPath, epochCountUsage),
		uintSetting("user-distribute-delay-with-shortfall", "uddws", protocol.MegapoolUserDistributeDelayShortfallPath, epochCountUsage),
		amountSetting("exit-deficit", "ed", protocol.MegapoolExitDeficitPath, floatEthUsage).withNote(" (requires Saturn 2)"),
		durationSetting("prestake-challenge-period", "pcp", protocol.MegapoolPrestakeChallengePeriodPath).withNote(" (requires Saturn 2)"),
		boolSetting("is-stake-without-proof-enabled", "swpe", protocol.MegapoolStakeWithoutProofEnabledPath).withNote(" (requires Saturn 2)"),
		fractionSetting("penalty-threshold", "pt", protocol.MegapoolPenaltyThreshold, percentUsage),
	}},
	{"performance", "perf", "Performance exit settings (RPIP-73)", protocol.NetworkSettingsContractName, []settingCommand{
		boolSetting("exits-enabled", "ee", protocol.PerformanceExitsEnabledSettingPath),
		uintSetting("period", "p", protocol.PerformancePeriodSettingPath, epochCountUsage),
		uintSetting("proof-buffer", "pb", protocol.ProofBufferSettingPath, epochCountUsage),
		fractionSetting("threshold", "t", protocol.PerformanceThresholdSettingPath, percentUsage),
		durationSetting("challenge-period", "cp", protocol.PerformanceChallengePeriodSettingPath),
		amountSetting("challenge-bond", "cb", protocol.PerformanceChallengeBondSettingPath, floatRplUsage),
	}},
	{"exit", "x", "Exit request settings (RPIP-80)", protocol.NetworkSettingsContractName, []settingCommand{
		durationSetting("cooperative-exit-phase", "cep", protocol.CooperativeExitPhaseSettingPath),
		amountSetting("did-not-exit-penalty-base", "dnepb", protocol.DidNotExitPenaltyBaseSettingPath, floatEthUsage),
		durationSetting("did-not-exit-base", "dneb", protocol.DidNotExitBaseSettingPath),
		amountSetting("did-not-exit-backoff", "dnebo", protocol.DidNotExitBackoffSettingPath, floatMultiplierUsage),
	}},
}

// This setting takes a list of addresses, so it doesn't work like the others
var allowListedControllersCommand = &cli.Command{
	Name:      "allow-listed-controllers",
	Aliases:   []string{"alc"},
	Usage:     fmt.Sprintf("Propose updating the %s setting", protocol.NetworkAllowListedControllersPath),
	UsageText: "rocketpool pdao propose setting network allow-listed-controllers",
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:    "yes",
			Aliases: []string{"y"},
			Usage:   "Automatically confirm all interactive questions",
		},
		&cli.StringFlag{
			Name:  "to-json",
			Usage: "Write this setting to a JSON file instead of submitting a proposal (creates the file or appends to it)",
		},
		&cli.StringFlag{
			Name:    "addressList",
			Aliases: []string{"a"},
			Usage:   "One or more addresses, separated by commas with no spaces",
		},
	},
	Action: func(ctx context.Context, c *cli.Command) error {

		// Validate args
		if err := cliutils.ValidateArgCount(c, 0); err != nil {
			return err
		}
		// Run
		return setAllowListedControllers(c.String("addressList"), c.Bool("yes"), c.String("to-json"))

	},
}

// A setting that can be true or false
func boolSetting(name string, alias string, path string) settingCommand {
	return settingCommand{name: name, alias: alias, path: path, usage: boolUsage,
		parse: func(_ *cli.Command, value string) (string, error) {
			val, err := cliutils.ValidateBool("value", value)
			return fmt.Sprint(val), err
		},
	}
}

// A length of time, which is stored in seconds
func durationSetting(name string, alias string, path string) settingCommand {
	return settingCommand{name: name, alias: alias, path: path, usage: durationUsage,
		parse: func(_ *cli.Command, value string) (string, error) {
			val, err := cliutils.ValidateDuration("value", value)
			return fmt.Sprint(uint64(val.Seconds())), err
		},
	}
}

// An integer that's greater than 0
func uintSetting(name string, alias string, path string, usage string) settingCommand {
	return settingCommand{name: name, alias: alias, path: path, usage: usage,
		parse: func(_ *cli.Command, value string) (string, error) {
			val, err := cliutils.ValidatePositiveUint("value", value)
			return fmt.Sprint(val), err
		},
	}
}

// A decimal number with no upper limit, which is stored in wei
func amountSetting(name string, alias string, path string, usage string) settingCommand {
	return decimalSetting(name, alias, path, usage, false)
}

// A decimal number from 0 to 1, which is stored in wei
func fractionSetting(name string, alias string, path string, usage string) settingCommand {
	return decimalSetting(name, alias, path, usage, true)
}

func decimalSetting(name string, alias string, path string, usage string, isFraction bool) settingCommand {
	return settingCommand{name: name, alias: alias, path: path, usage: usage, raw: true,
		parse: func(c *cli.Command, value string) (string, error) {
			val, err := cliutils.ValidateFloat(c.Bool("raw"), "value", value, isFraction, c.Bool("yes"))
			if err != nil {
				return "", err
			}
			return val.String(), nil
		},
	}
}

// Removes the --raw flag from a setting
func (setting settingCommand) withoutRaw() settingCommand {
	setting.raw = false
	return setting
}

// Adds a note to a setting's help text
func (setting settingCommand) withNote(note string) settingCommand {
	setting.note = note
	return setting
}

// Creates the command for each group of settings
func createSettingCommands() []*cli.Command {
	groupCommands := make([]*cli.Command, len(settingGroups))
	for i, group := range settingGroups {
		commands := make([]*cli.Command, len(group.settings))
		for j, setting := range group.settings {
			commands[j] = setting.createCommand(group)
		}
		groupCommands[i] = &cli.Command{
			Name:     group.name,
			Aliases:  []string{group.alias},
			Usage:    group.usage,
			Commands: commands,
		}
	}
	return groupCommands
}

func (setting settingCommand) createCommand(group settingGroup) *cli.Command {
	if setting.command != nil {
		return setting.command
	}

	var flags []cli.Flag
	if setting.raw {
		flags = append(flags, &cli.BoolFlag{
			Name:  "raw",
			Usage: "Add this flag if your setting is an 18-decimal-fixed-point-integer (wei) value instead of a float",
		})
	}
	flags = append(flags,
		&cli.BoolFlag{
			Name:    "yes",
			Aliases: []string{"y"},
			Usage:   "Automatically confirm all interactive questions",
		},
		&cli.StringFlag{
			Name:  "to-json",
			Usage: "Write this setting to a JSON file instead of submitting a proposal (creates the file or appends to it)",
		},
	)

	return &cli.Command{
		Name:      setting.name,
		Aliases:   []string{setting.alias},
		Usage:     fmt.Sprintf("Propose updating the %s setting%s; %s", setting.path, setting.note, setting.usage),
		UsageText: fmt.Sprintf("rocketpool pdao propose setting %s %s value", group.name, setting.name),
		Flags:     flags,
		Action: func(ctx context.Context, c *cli.Command) error {

			// Validate args
			if err := cliutils.ValidateArgCount(c, 1); err != nil {
				return err
			}
			value, err := setting.parse(c, c.Args().Get(0))
			if err != nil {
				return err
			}

			// Run
			return proposeSetting(group.contract, setting.path, value, c.Bool("yes"), c.String("to-json"))

		},
	}
}
