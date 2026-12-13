package pdao

import (
	"fmt"

	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/units"
)

func getSettings() error {
	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	// Get all PDAO settings
	response, err := rp.PDAOGetSettings()
	if err != nil {
		return err
	}

	// Auction
	fmt.Println("== Auction Settings ==")
	fmt.Printf("\tCreating New Lot Enabled: %t\n", response.Auction.IsCreateLotEnabled)
	fmt.Printf("\tBidding on Lots Enabled:  %t\n", response.Auction.IsBidOnLotEnabled)
	fmt.Printf("\tMin ETH per Lot:          %.6f ETH\n", response.Auction.LotMinimumEthValue.ToEth())
	fmt.Printf("\tMax ETH per Lot:          %.6f ETH\n", response.Auction.LotMaximumEthValue.ToEth())
	fmt.Printf("\tLot Duration:             %s\n", response.Auction.LotDuration)
	fmt.Printf("\tStarting Price Ratio:     %.2f%%\n", units.Percent(response.Auction.LotStartingPriceRatio.ToEth().Decimal))
	fmt.Printf("\tReserve Price Ratio:      %.2f%%\n", units.Percent(response.Auction.LotReservePriceRatio.ToEth().Decimal))
	fmt.Println()

	// Deposit
	fmt.Println("== Deposit Settings ==")
	fmt.Printf("\tPool Deposits Enabled:              %t\n", response.Deposit.IsDepositingEnabled)
	fmt.Printf("\tDeposit Assignments Enabled:        %t\n", response.Deposit.AreDepositAssignmentsEnabled)
	fmt.Printf("\tMin Pool Deposit:                   %.6f ETH\n", response.Deposit.MinimumDeposit.ToEth())
	fmt.Printf("\tMax Deposit Pool Size:              %.6f ETH\n", response.Deposit.MaximumDepositPoolSize.ToEth())
	fmt.Printf("\tMax Total Assigns Per Deposit:      %d\n", response.Deposit.MaximumAssignmentsPerDeposit)
	fmt.Printf("\tMax Socialized Assigns Per Deposit: %d\n", response.Deposit.MaximumSocialisedAssignmentsPerDeposit)
	fmt.Printf("\tDeposit Fee:                        %.2f%%\n", units.Percent(response.Deposit.DepositFee.ToEth().Decimal))
	fmt.Printf("\tExpress Queue Rate:                 %d\n", response.Deposit.ExpressQueueRate)
	fmt.Printf("\tExpress Queue Tickets Provision:    %d\n", response.Deposit.ExpressQueueTicketsBaseProvision)
	fmt.Println()

	// Inflation
	fmt.Println("== Inflation Settings ==")
	fmt.Printf("\tInterval Rate:  %.6f\n", response.Inflation.IntervalRate.ToEth())
	fmt.Printf("\tInterval Start: %s\n", response.Inflation.StartTime)
	fmt.Println()

	// Minipool
	fmt.Println("== Minipool Settings ==")
	fmt.Printf("\tMark as Withdrawable Enabled: %t\n", response.Minipool.IsSubmitWithdrawableEnabled)
	fmt.Printf("\tStaking Launch Timeout:       %s\n", response.Minipool.LaunchTimeout)
	fmt.Printf("\tBond Reduction Enabled:       %t\n", response.Minipool.IsBondReductionEnabled)
	fmt.Printf("\tMax Number of Minipools:      %d\n", response.Minipool.MaximumCount)
	fmt.Printf("\tUser Distribute Start Wait:   %s\n", response.Minipool.UserDistributeWindowStart)
	fmt.Printf("\tUser Distribute Window:       %s\n", response.Minipool.UserDistributeWindowLength)
	// MaximumPenaltyCount is not live on devnet yet
	// fmt.Printf("\tMax Penalty Count:            %d\n", response.Minipool.MaximumPenaltyCount)

	fmt.Println()

	// Network
	fmt.Println("== Network Settings ==")
	fmt.Printf("\toDAO Consensus Quorum:                        %.2f%%\n", units.Percent(response.Network.OracleDaoConsensusThreshold.ToEth().Decimal))
	fmt.Printf("\tNode Penalty Quorum:                          %.2f%%\n", units.Percent(response.Network.NodePenaltyThreshold.ToEth().Decimal))
	fmt.Printf("\tPenalty Size:                                 %.2f%%\n", units.Percent(response.Network.PerPenaltyRate.ToEth().Decimal))
	fmt.Printf("\tBalance Submission Enabled:                   %t\n", response.Network.IsSubmitBalancesEnabled)
	fmt.Printf("\tBalance Submission Freq:                      %s\n", response.Network.SubmitBalancesFrequency)
	fmt.Printf("\tPrice Submission Enabled:                     %t\n", response.Network.IsSubmitPricesEnabled)
	fmt.Printf("\tPrice Submission Freq:                        %s\n", response.Network.SubmitPricesFrequency)
	fmt.Printf("\tMin Commission:                               %.2f%%\n", units.Percent(response.Network.MinimumNodeFee.ToEth().Decimal))
	fmt.Printf("\tTarget Commission:                            %.2f%%\n", units.Percent(response.Network.TargetNodeFee.ToEth().Decimal))
	fmt.Printf("\tMax Commission:                               %.2f%%\n", units.Percent(response.Network.MaximumNodeFee.ToEth().Decimal))
	fmt.Printf("\tCommission Demand Range:                      %.6f ETH\n", response.Network.NodeFeeDemandRange.ToEth())
	fmt.Printf("\trETH Collateral Target:                       %.2f%%\n", units.Percent(response.Network.TargetRethCollateralRate.ToEth().Decimal))
	fmt.Printf("\tRewards Submission Enabled:                   %t\n", response.Network.IsSubmitRewardsEnabled)
	fmt.Printf("\tNode Commission Share:                        %.2f%%\n", units.Percent(response.Network.NodeCommissionShare.ToEth().Decimal))
	fmt.Printf("\tNode Commission Share Security Council Adder: %.2f%%\n", units.Percent(response.Network.NodeCommissionShareSecurityCouncilAdder.ToEth().Decimal))
	fmt.Printf("\tVoter Share:                                  %.2f%%\n", units.Percent(response.Network.VoterShare.ToEth().Decimal))
	fmt.Printf("\tProtocol DAO Share:                           %.2f%%\n", units.Percent(response.Network.ProtocolDAOShare.ToEth().Decimal))
	fmt.Printf("\tMax Commission Share Security Council Adder:  %.2f%%\n", units.Percent(response.Network.MaxNodeShareSecurityCouncilAdder.ToEth().Decimal))
	fmt.Printf("\tMax rETH balance delta:                       %.2f%%\n", units.Percent(response.Network.MaxRethBalanceDelta.ToEth().Decimal))
	fmt.Printf("\tAllow listed controllers:                     %v\n", response.Network.AllowListedControllers)
	fmt.Printf("\trETH Deposit Delay:                           %d Blocks\n", response.Network.RethDepositDelay)
	fmt.Println()

	// Node
	fmt.Println("== Node Settings ==")
	fmt.Printf("\tRegistration Enabled:          %t\n", response.Node.IsRegistrationEnabled)
	fmt.Printf("\tSmoothing Pool Opt-In Enabled: %t\n", response.Node.IsSmoothingPoolRegistrationEnabled)
	fmt.Printf("\tNode Deposits Enabled:         %t\n", response.Node.IsDepositingEnabled)
	fmt.Printf("\tVacant Minipools Enabled:      %t\n", response.Node.AreVacantMinipoolsEnabled)
	fmt.Printf("\tReduced Bond:                  %.6f ETH\n", response.Node.ReducedBond)
	fmt.Printf("\tNode Unstaking Period:         %s\n", response.Node.NodeUnstakingPeriod)
	fmt.Printf("\tWithdrawal Cooldown:           %s\n", response.Node.WithdrawalCooldown)
	fmt.Printf("\tMax Stake For Voting Power:    %.2f%%\n", units.Percent(response.Node.MaximumStakeForVotingPower.ToEth().Decimal))
	fmt.Printf("\tMin Legacy RPL Stake:          %s\n", response.Node.MinimumLegacyRplStake)
	fmt.Println()

	// Proposals
	fmt.Println("== Proposal Settings ==")
	fmt.Printf("\tVoting Window (Phase 1): %s\n", response.Proposals.VotePhase1Time)
	fmt.Printf("\tVoting Window (Phase 2): %s\n", response.Proposals.VotePhase2Time)
	fmt.Printf("\tVoting Start Delay:      %s\n", response.Proposals.VoteDelayTime)
	fmt.Printf("\tExecute Window:          %s\n", response.Proposals.ExecuteTime)
	fmt.Printf("\tBond per Proposal:       %.6f RPL\n", response.Proposals.ProposalBond.ToEth())
	fmt.Printf("\tBond per Challenge:      %.6f RPL\n", response.Proposals.ChallengeBond.ToEth())
	fmt.Printf("\tChallenge Response Time: %s\n", response.Proposals.ChallengePeriod)
	fmt.Printf("\tQuorum:                  %.2f%%\n", units.Percent(response.Proposals.Quorum.ToEth().Decimal))
	fmt.Printf("\tVeto Quorum:             %.2f%%\n", units.Percent(response.Proposals.VetoQuorum.ToEth().Decimal))
	fmt.Printf("\tTarget Block Age Limit:  %d Blocks\n", response.Proposals.MaxBlockAge)
	fmt.Println()

	// Rewards
	fmt.Println("== Rewards Settings ==")
	fmt.Printf("\tInterval Length: %s\n", response.Rewards.IntervalTime)
	fmt.Println()

	// Security
	fmt.Println("== Security Settings ==")
	fmt.Printf("\tMember Quorum:         %.2f%%\n", units.Percent(response.Security.MembersQuorum.ToEth().Decimal))
	fmt.Printf("\tMember Leave Time:     %s\n", response.Security.MembersLeaveTime)
	fmt.Printf("\tProposal Vote Time:    %s\n", response.Security.ProposalVoteTime)
	fmt.Printf("\tProposal Execute Time: %s\n", response.Security.ProposalExecuteTime)
	fmt.Printf("\tProposal Action Time:  %s\n", response.Security.ProposalActionTime)
	fmt.Printf("\tUpgrade Veto Quorum:   %.2f%%\n", units.Percent(response.Security.UpgradeVetoQuorum.ToEth().Decimal))
	fmt.Printf("\tUpgrade Delay:         %s\n", response.Security.UpgradeDelay)
	fmt.Println()

	if response.Saturn2Deployed {
		// Performance
		fmt.Println("== Performance Settings ==")
		fmt.Printf("\tPerformance Exits Enabled:   %t\n", response.Performance.ExitsEnabled)
		fmt.Printf("\tPerformance Period:          %d Epochs\n", response.Performance.Period)
		fmt.Printf("\tProof Buffer:                %d Epochs\n", response.Performance.ProofBuffer)
		fmt.Printf("\tPerformance Threshold:       %.2f%%\n", units.Percent(response.Performance.Threshold.ToEth().Decimal))
		fmt.Printf("\tChallenge Period:            %s\n", response.Performance.ChallengePeriod)
		fmt.Printf("\tChallenge Bond:              %.6f RPL\n", response.Performance.ChallengeBond.ToEth())
		fmt.Println()

		// Exit
		fmt.Println("== Exit Settings (RPIP-80) ==")
		fmt.Printf("\tCooperative Exit Phase:      %.0f Hours\n", response.Exit.CooperativeExitPhase.Hours())
		fmt.Printf("\tDid Not Exit Penalty Base:   %.6f ETH\n", response.Exit.DidNotExitPenaltyBase.ToEth())
		fmt.Printf("\tDid Not Exit Base:           %s\n", response.Exit.DidNotExitBase)
		fmt.Printf("\tDid Not Exit Backoff:        %.2fx\n", response.Exit.DidNotExitBackoff.ToEth())
		fmt.Println()
	}

	// Megapool
	fmt.Println("== Megapool Settings ==")
	fmt.Printf("\tTime Before Dissolve:                   %s\n", response.Megapool.TimeBeforeDissolve)
	fmt.Printf("\tDissolve Penalty:                       %.6f ETH\n", response.Megapool.DissolvePenalty.ToEth())
	fmt.Printf("\tMax ETH penalty:                        %.6f ETH\n", response.Megapool.MaximumEthPenalty.ToEth())
	fmt.Printf("\tNotify Threshold:                       %d Epochs\n", response.Megapool.NotifyThreshold)
	fmt.Printf("\tLate Notify Fine:                       %.6f ETH\n", response.Megapool.LateNotifyFine.ToEth())
	fmt.Printf("\tUser Distribute Delay:                  %d Epochs\n", response.Megapool.UserDistributeDelay)
	fmt.Printf("\tUser Distribute Delay with Shortfall:   %d Epochs\n", response.Megapool.UserDistributeDelayWithShortfall)
	fmt.Printf("\tPenalty Threshold:                      %.2f%%\n", units.Percent(response.Megapool.PenaltyThreshold.ToEth().Decimal))
	if response.Saturn2Deployed {
		fmt.Printf("\tExit Deficit:                           %.6f ETH\n", response.Megapool.ExitDeficit.ToEth())
		fmt.Printf("\tPrestake Challenge Period:              %s\n", response.Megapool.PrestakeChallengePeriod)
		fmt.Printf("\tStake Without Proof Enabled:            %t\n", response.Megapool.StakeWithoutProofEnabled)
	}

	return nil
}
