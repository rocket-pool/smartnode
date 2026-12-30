package proposals

import (
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/shared"
	"github.com/rocket-pool/smartnode/shared/services/config"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

func newTestProposalManager(t *testing.T, depthPerRound uint64) (*ProposalManager, *config.RocketPoolConfig) {
	t.Helper()
	cfg, err := config.NewRocketPoolConfig(t.TempDir(), true)
	if err != nil {
		t.Fatalf("NewRocketPoolConfig: %v", err)
	}
	cfg.Smartnode.Network.Value = cfgtypes.Network("mainnet")

	viMgr, err := NewVotingInfoSnapshotManager(nil, cfg, nil)
	if err != nil {
		t.Fatalf("NewVotingInfoSnapshotManager: %v", err)
	}
	netMgr, err := NewNetworkTreeManager(nil, cfg)
	if err != nil {
		t.Fatalf("NewNetworkTreeManager: %v", err)
	}
	nodeMgr, err := NewNodeTreeManager(nil, cfg)
	if err != nil {
		t.Fatalf("NewNodeTreeManager: %v", err)
	}

	pm := &ProposalManager{
		viSnapshotMgr:    viMgr,
		networkTreeMgr:   netMgr,
		nodeTreeMgr:      nodeMgr,
		cfg:              cfg,
		snapshotCache:    make(map[uint32]*VotingInfoSnapshot),
		networkTreeCache: make(map[uint32]*NetworkVotingTree),
		nodeTreeCache:    make(map[nodeTreeCacheKey]*NodeVotingTree),
		depthPerRound:    depthPerRound,
		hasDepthPerRound: true,
	}
	return pm, cfg
}

func makeTestSnapshot(blockNumber uint32, nodeCount int) *VotingInfoSnapshot {
	infos := make([]types.NodeVotingInfo, nodeCount)
	for i := range nodeCount {
		addr := common.BigToAddress(big.NewInt(int64(i + 1)))
		infos[i] = types.NodeVotingInfo{
			NodeAddress: addr,
			Delegate:    addr,
			VotingPower: big.NewInt(int64((i + 1) * 1000)),
		}
	}
	return &VotingInfoSnapshot{
		SmartnodeVersion: shared.RocketPoolVersion(),
		Network:          cfgtypes.Network("mainnet"),
		BlockNumber:      blockNumber,
		Info:             infos,
	}
}

func TestGetArtifactsForChallengeResponseCachesAndAvoidsNodeTreeDiskWrites(t *testing.T) {
	const (
		blockNumber   uint32 = 123456
		depthPerRound uint64 = 2
		nodeCount            = 8 // 8 leaves -> network tree indices 1..15; node tree indices >= 8
	)

	pm, cfg := newTestProposalManager(t, depthPerRound)
	snapshot := makeTestSnapshot(blockNumber, nodeCount)

	// Persist snapshot and network tree to disk so initial load succeeds from disk.
	if err := pm.viSnapshotMgr.SaveToFile(snapshot); err != nil {
		t.Fatalf("SaveToFile(snapshot): %v", err)
	}
	netTree := pm.networkTreeMgr.CreateNetworkVotingTree(snapshot, depthPerRound)
	if err := pm.networkTreeMgr.SaveToFile(netTree); err != nil {
		t.Fatalf("SaveToFile(netTree): %v", err)
	}

	// First call loads snapshot & network tree from disk into memory cache.
	root1, pollard1, err := pm.GetArtifactsForChallengeResponse(blockNumber, 2)
	if err != nil {
		t.Fatalf("GetArtifactsForChallengeResponse(network idx 2): %v", err)
	}
	if len(pollard1) == 0 {
		t.Fatal("expected non-empty pollard for network tree index 2")
	}

	// Remove the snapshot and network tree files from disk; subsequent calls
	// MUST succeed from the in-memory cache without re-reading disk.
	if err := os.RemoveAll(filepath.Join(cfg.Smartnode.GetVotingPath(), votingInfoSnapshotPathFolderName)); err != nil {
		t.Fatalf("removing vi-info dir: %v", err)
	}
	if err := os.RemoveAll(filepath.Join(cfg.Smartnode.GetVotingPath(), networkPathFolderName)); err != nil {
		t.Fatalf("removing network-trees dir: %v", err)
	}

	root1Again, pollard1Again, err := pm.GetArtifactsForChallengeResponse(blockNumber, 2)
	if err != nil {
		t.Fatalf("cached GetArtifactsForChallengeResponse(network idx 2): %v", err)
	}
	if root1Again.Hash != root1.Hash || root1Again.Sum.Cmp(root1.Sum) != 0 || len(pollard1Again) != len(pollard1) {
		t.Fatalf("cached network tree response mismatch")
	}

	// Now challenge indices inside EVERY node tree (virtual leaf indices 8..15).
	// Verify each matches the tree built by CreateNodeVotingTree and writes ZERO
	// node-tree files to disk.
	nodeTreesDir := filepath.Join(cfg.Smartnode.GetVotingPath(), nodePathFolderName)
	for nodeIdx := uint64(0); nodeIdx < nodeCount; nodeIdx++ {
		virtualLeafIdx := uint64(nodeCount) + nodeIdx
		root, pollard, err := pm.GetArtifactsForChallengeResponse(blockNumber, virtualLeafIdx)
		if err != nil {
			t.Fatalf("GetArtifactsForChallengeResponse(node %d, virtual idx %d): %v", nodeIdx, virtualLeafIdx, err)
		}

		expectedTree := pm.nodeTreeMgr.CreateNodeVotingTree(snapshot, nodeIdx, virtualLeafIdx, depthPerRound)
		expRoot, expPollard := expectedTree.GetArtifactsForChallengeResponse(virtualLeafIdx)
		if root.Hash != expRoot.Hash || root.Sum.Cmp(expRoot.Sum) != 0 {
			t.Fatalf("node %d root mismatch: got (%s, %s), want (%s, %s)", nodeIdx, root.Hash, root.Sum, expRoot.Hash, expRoot.Sum)
		}
		if len(pollard) != len(expPollard) {
			t.Fatalf("node %d pollard len = %d, want %d", nodeIdx, len(pollard), len(expPollard))
		}
		for i := range pollard {
			if pollard[i].Hash != expPollard[i].Hash || pollard[i].Sum.Cmp(expPollard[i].Sum) != 0 {
				t.Fatalf("node %d pollard[%d] mismatch", nodeIdx, i)
			}
		}
	}

	// Confirm no node-tree .json.zst files were written to disk.
	entries, err := os.ReadDir(nodeTreesDir)
	if err != nil {
		t.Fatalf("ReadDir(node-trees): %v", err)
	}
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".zst" {
			t.Fatalf("unexpected compressed node tree file written to disk: %s", entry.Name())
		}
	}
}

func TestProposalManagerCacheEvictionBoundsMemory(t *testing.T) {
	pm, _ := newTestProposalManager(t, 2)

	for i := uint32(1); i <= maxCachedBlocks+3; i++ {
		snap := makeTestSnapshot(i, 4)
		pm.cacheSnapshot(i, snap)
		pm.cacheNetworkTree(i, pm.networkTreeMgr.CreateNetworkVotingTree(snap, 2))
	}
	if len(pm.snapshotCache) > maxCachedBlocks {
		t.Fatalf("snapshotCache len = %d, exceeds bound %d", len(pm.snapshotCache), maxCachedBlocks)
	}
	if len(pm.networkTreeCache) > maxCachedBlocks {
		t.Fatalf("networkTreeCache len = %d, exceeds bound %d", len(pm.networkTreeCache), maxCachedBlocks)
	}

	snap := makeTestSnapshot(1, 32)
	for i := uint64(0); i < maxCachedNodeTrees+5; i++ {
		tree := pm.nodeTreeMgr.CreateNodeVotingTree(snap, i, 32+i, 2)
		pm.cacheNodeTree(1, i, tree)
	}
	if len(pm.nodeTreeCache) > maxCachedNodeTrees {
		t.Fatalf("nodeTreeCache len = %d, exceeds bound %d", len(pm.nodeTreeCache), maxCachedNodeTrees)
	}
}
