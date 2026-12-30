package proposals

import (
	"fmt"
	"sync"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/dao/protocol"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/types"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/units"
)

const (
	maxCachedBlocks    = 4
	maxCachedNodeTrees = 16
)

type nodeTreeCacheKey struct {
	blockNumber uint32
	nodeIndex   uint64
}

type ProposalManager struct {
	viSnapshotMgr  *VotingInfoSnapshotManager
	networkTreeMgr *NetworkTreeManager
	nodeTreeMgr    *NodeTreeManager
	stateMgr       state.NetworkStateProvider

	log       *log.ColorLogger
	logPrefix string
	cfg       *config.RocketPoolConfig
	rp        *rocketpool.RocketPool
	bc        beacon.Client

	cacheMu          sync.Mutex
	snapshotCache    map[uint32]*VotingInfoSnapshot
	networkTreeCache map[uint32]*NetworkVotingTree
	nodeTreeCache    map[nodeTreeCacheKey]*NodeVotingTree
	depthPerRound    uint64
	hasDepthPerRound bool
}

func NewProposalManager(log *log.ColorLogger, cfg *config.RocketPoolConfig, rp *rocketpool.RocketPool, bc beacon.Client) (*ProposalManager, error) {
	viSnapshotMgr, err := NewVotingInfoSnapshotManager(log, cfg, rp)
	if err != nil {
		return nil, fmt.Errorf("error creating voting info manager: %w", err)
	}

	networkMgr, err := NewNetworkTreeManager(log, cfg)
	if err != nil {
		return nil, fmt.Errorf("error creating network tree manager: %w", err)
	}

	nodeMgr, err := NewNodeTreeManager(log, cfg)
	if err != nil {
		return nil, fmt.Errorf("error creating node tree manager: %w", err)
	}

	stateMgr := state.NewNetworkStateManager(rp, cfg.Smartnode.GetStateManagerContracts(), bc, log)

	logPrefix := "[PDAO Proposals]"
	return &ProposalManager{
		viSnapshotMgr:  viSnapshotMgr,
		networkTreeMgr: networkMgr,
		nodeTreeMgr:    nodeMgr,
		stateMgr:       stateMgr,

		log:              log,
		logPrefix:        logPrefix,
		cfg:              cfg,
		rp:               rp,
		bc:               bc,
		snapshotCache:    make(map[uint32]*VotingInfoSnapshot),
		networkTreeCache: make(map[uint32]*NetworkVotingTree),
		nodeTreeCache:    make(map[nodeTreeCacheKey]*NodeVotingTree),
	}, nil
}

func (m *ProposalManager) CreateLatestFinalizedTree() (uint32, *NetworkVotingTree, error) {
	// Get the latest finalized block
	block, err := m.stateMgr.GetLatestFinalizedBeaconBlock()
	if err != nil {
		return 0, nil, fmt.Errorf("error determining latest finalized block: %w", err)
	}
	blockNumber := uint32(block.ExecutionBlockNumber)

	// Get the network tree for the block
	tree, err := m.GetNetworkTree(blockNumber, nil)
	if err != nil {
		return 0, nil, err
	}

	return blockNumber, tree, nil
}

func (m *ProposalManager) CreatePollardForProposal() (uint32, []*types.VotingTreeNode, error) {
	blockNumber, tree, err := m.CreateLatestFinalizedTree()
	if err != nil {
		return 0, nil, err
	}

	_, pollard := tree.GetPollardForProposal()
	return blockNumber, pollard, nil
}

func (m *ProposalManager) GetPollardForProposal(blockNumber uint32) ([]*types.VotingTreeNode, error) {
	tree, err := m.GetNetworkTree(blockNumber, nil)
	if err != nil {
		return nil, err
	}

	_, pollard := tree.GetPollardForProposal()
	return pollard, nil
}

func (m *ProposalManager) GetVotingInfoSnapshot(blockNumber uint32) (*VotingInfoSnapshot, error) {
	if cached := m.getCachedSnapshot(blockNumber); cached != nil {
		return cached, nil
	}

	snapshot, err := m.viSnapshotMgr.LoadFromDisk(blockNumber)
	if err != nil {
		m.logMessage("Loading voting info snapshot for block %d failed: %s; regenerating snapshot.", blockNumber, err.Error())
	} else if snapshot != nil {
		m.cacheSnapshot(blockNumber, snapshot)
		return snapshot, nil
	}

	// Generate the snapshot
	m.logMessage("Voting info snapshot for block %d didn't exist, creating one.", blockNumber)
	snapshot, err = m.viSnapshotMgr.CreateVotingInfoSnapshot(blockNumber)
	if err != nil {
		return nil, fmt.Errorf("error creating voting info snapshot for block %d: %w", blockNumber, err)
	}
	err = m.viSnapshotMgr.SaveToFile(snapshot)
	if err != nil {
		return nil, fmt.Errorf("error saving voting info snapshot for block %d: %w", blockNumber, err)
	}
	m.cacheSnapshot(blockNumber, snapshot)
	return snapshot, nil
}

func (m *ProposalManager) GetNetworkTree(blockNumber uint32, snapshot *VotingInfoSnapshot) (*NetworkVotingTree, error) {
	if cached := m.getCachedNetworkTree(blockNumber); cached != nil {
		return cached, nil
	}

	// Try to load the network tree from disk
	tree, err := m.networkTreeMgr.LoadFromDisk(blockNumber)
	if err != nil {
		m.logMessage("Loading network tree for block %d failed: %s; regenerating tree.", blockNumber, err.Error())
	} else if tree != nil {
		m.cacheNetworkTree(blockNumber, tree)
		return tree, nil
	}

	// Try to load the voting info snapshot from disk or create it
	m.logMessage("Network tree for block %d didn't exist, creating one.", blockNumber)
	if snapshot == nil {
		snapshot, err = m.GetVotingInfoSnapshot(blockNumber)
		if err != nil {
			return nil, err
		}
	}

	// Get the depth per round
	depthPerRound, err := m.getDepthPerRound()
	if err != nil {
		return nil, err
	}

	// Generate the tree
	tree = m.networkTreeMgr.CreateNetworkVotingTree(snapshot, depthPerRound)
	err = m.networkTreeMgr.SaveToFile(tree)
	if err != nil {
		return nil, fmt.Errorf("error saving tree for block %d: %w", blockNumber, err)
	}
	m.cacheNetworkTree(blockNumber, tree)
	return tree, nil
}

func (m *ProposalManager) GetNodeTree(blockNumber uint32, nodeIndex uint64, snapshot *VotingInfoSnapshot) (*NodeVotingTree, error) {
	if cached := m.getCachedNodeTree(blockNumber, nodeIndex); cached != nil {
		return cached, nil
	}

	// Try to load the node tree from disk
	tree, err := m.nodeTreeMgr.LoadFromDisk(blockNumber, nodeIndex)
	if err != nil {
		m.logMessage("Loading node tree for block %d, node index %d failed: %s; regenerating tree.", blockNumber, nodeIndex, err.Error())
	} else if tree != nil {
		m.cacheNodeTree(blockNumber, nodeIndex, tree)
		return tree, nil
	}

	// Try to load the voting info snapshot from disk or create it
	m.logMessage("Node tree for block %d, node index %d didn't exist, creating one.", blockNumber, nodeIndex)
	if snapshot == nil {
		snapshot, err = m.GetVotingInfoSnapshot(blockNumber)
		if err != nil {
			return nil, err
		}
	}

	// Get the depth per round
	depthPerRound, err := m.getDepthPerRound()
	if err != nil {
		return nil, err
	}

	// Generate the tree
	treeIndex := getTreeNodeIndexFromRPNodeIndex(snapshot, nodeIndex)
	tree = m.nodeTreeMgr.CreateNodeVotingTree(snapshot, nodeIndex, treeIndex, depthPerRound)
	err = m.nodeTreeMgr.SaveToFile(tree)
	if err != nil {
		return nil, fmt.Errorf("error saving tree for block %d, node index %d: %w", blockNumber, nodeIndex, err)
	}
	m.cacheNodeTree(blockNumber, nodeIndex, tree)
	return tree, nil
}

// getNodeTreeInMemory returns the node tree for challenge defense without
// reading from or writing compressed tree files to disk. Under challenge spam
// targeting many distinct node trees, writing each tree with best-effort zstd
// compression and re-sorting the checksum table is both slow and a disk DoS.
func (m *ProposalManager) getNodeTreeInMemory(blockNumber uint32, nodeIndex uint64, snapshot *VotingInfoSnapshot) (*NodeVotingTree, error) {
	if cached := m.getCachedNodeTree(blockNumber, nodeIndex); cached != nil {
		return cached, nil
	}
	if snapshot == nil {
		var err error
		snapshot, err = m.GetVotingInfoSnapshot(blockNumber)
		if err != nil {
			return nil, err
		}
	}
	depthPerRound, err := m.getDepthPerRound()
	if err != nil {
		return nil, err
	}
	treeIndex := getTreeNodeIndexFromRPNodeIndex(snapshot, nodeIndex)
	tree := m.nodeTreeMgr.CreateNodeVotingTree(snapshot, nodeIndex, treeIndex, depthPerRound)
	m.cacheNodeTree(blockNumber, nodeIndex, tree)
	return tree, nil
}

func (m *ProposalManager) getDepthPerRound() (uint64, error) {
	m.cacheMu.Lock()
	if m.hasDepthPerRound {
		d := m.depthPerRound
		m.cacheMu.Unlock()
		return d, nil
	}
	m.cacheMu.Unlock()

	depthPerRound, err := protocol.GetDepthPerRound(m.rp, nil)
	if err != nil {
		return 0, err
	}

	m.cacheMu.Lock()
	m.depthPerRound = depthPerRound
	m.hasDepthPerRound = true
	m.cacheMu.Unlock()
	return depthPerRound, nil
}

func (m *ProposalManager) getCachedSnapshot(blockNumber uint32) *VotingInfoSnapshot {
	m.cacheMu.Lock()
	defer m.cacheMu.Unlock()
	return m.snapshotCache[blockNumber]
}

func (m *ProposalManager) cacheSnapshot(blockNumber uint32, snapshot *VotingInfoSnapshot) {
	m.cacheMu.Lock()
	defer m.cacheMu.Unlock()
	if m.snapshotCache == nil {
		m.snapshotCache = make(map[uint32]*VotingInfoSnapshot)
	}
	if _, exists := m.snapshotCache[blockNumber]; !exists && len(m.snapshotCache) >= maxCachedBlocks {
		clear(m.snapshotCache)
	}
	m.snapshotCache[blockNumber] = snapshot
}

func (m *ProposalManager) getCachedNetworkTree(blockNumber uint32) *NetworkVotingTree {
	m.cacheMu.Lock()
	defer m.cacheMu.Unlock()
	return m.networkTreeCache[blockNumber]
}

func (m *ProposalManager) cacheNetworkTree(blockNumber uint32, tree *NetworkVotingTree) {
	m.cacheMu.Lock()
	defer m.cacheMu.Unlock()
	if m.networkTreeCache == nil {
		m.networkTreeCache = make(map[uint32]*NetworkVotingTree)
	}
	if _, exists := m.networkTreeCache[blockNumber]; !exists && len(m.networkTreeCache) >= maxCachedBlocks {
		clear(m.networkTreeCache)
	}
	m.networkTreeCache[blockNumber] = tree
}

func (m *ProposalManager) getCachedNodeTree(blockNumber uint32, nodeIndex uint64) *NodeVotingTree {
	m.cacheMu.Lock()
	defer m.cacheMu.Unlock()
	return m.nodeTreeCache[nodeTreeCacheKey{blockNumber: blockNumber, nodeIndex: nodeIndex}]
}

func (m *ProposalManager) cacheNodeTree(blockNumber uint32, nodeIndex uint64, tree *NodeVotingTree) {
	m.cacheMu.Lock()
	defer m.cacheMu.Unlock()
	if m.nodeTreeCache == nil {
		m.nodeTreeCache = make(map[nodeTreeCacheKey]*NodeVotingTree)
	}
	key := nodeTreeCacheKey{blockNumber: blockNumber, nodeIndex: nodeIndex}
	if _, exists := m.nodeTreeCache[key]; !exists && len(m.nodeTreeCache) >= maxCachedNodeTrees {
		clear(m.nodeTreeCache)
	}
	m.nodeTreeCache[key] = tree
}

// Get the artifacts required for voting on a proposal: the node's total delegated voting power, the node index, and a Merkle proof for the node's
// corresponding leaf index in the network tree
func (m *ProposalManager) GetArtifactsForVoting(blockNumber uint32, nodeAddress common.Address) (units.Wei, uint64, []types.VotingTreeNode, error) {
	// Get the voting info snapshot
	snapshot, err := m.GetVotingInfoSnapshot(blockNumber)
	if err != nil {
		return units.Wei{}, 0, nil, err
	}

	// Get the node nodeIndex
	nodeIndex, err := getRPNodeIndexFromSnapshot(snapshot, nodeAddress)
	if err != nil {
		return units.Wei{}, 0, nil, err
	}

	// Get the networkTree - used to build the merkle proof needed to vote
	networkTree, err := m.GetNetworkTree(blockNumber, snapshot)
	if err != nil {
		return units.Wei{}, 0, nil, err
	}

	// Get the networkTree - used to fetch the totalDelegatedVp for the node
	nodeTree, err := m.GetNodeTree(blockNumber, nodeIndex, snapshot)
	if err != nil {
		return units.Wei{}, 0, nil, err
	}

	// Get the artifacts
	var totalDelegatedVp units.Wei
	if nodeTree.Nodes[0].Sum != nil {
		totalDelegatedVp = units.NewWei(nodeTree.Nodes[0].Sum)
	}
	treeIndex := getTreeNodeIndexFromRPNodeIndex(snapshot, nodeIndex)
	proofPtrs := networkTree.generateMerkleProof(treeIndex)

	proof := make([]types.VotingTreeNode, len(proofPtrs))
	for i := range proofPtrs {
		proof[i] = *proofPtrs[i]
	}
	return totalDelegatedVp, nodeIndex, proof, nil
}

// Gets the root node and pollard for a proposer's response to a challenge against a tree node
func (m *ProposalManager) GetArtifactsForChallengeResponse(blockNumber uint32, challengedIndex uint64) (types.VotingTreeNode, []types.VotingTreeNode, error) {
	// Load the voting info snapshot
	snapshot, err := m.GetVotingInfoSnapshot(blockNumber)
	if err != nil {
		return types.VotingTreeNode{}, nil, err
	}

	// Get the proper tree
	rpNodeIndex := getRPNodeIndexFromTreeNodeIndex(snapshot, challengedIndex)
	var tree *VotingTree
	if rpNodeIndex == nil {
		// This is a node in the network tree
		networkTree, err := m.GetNetworkTree(blockNumber, snapshot)
		if err != nil {
			return types.VotingTreeNode{}, nil, err
		}
		tree = networkTree.VotingTree
	} else {
		// This is a node in a node tree; build in memory to avoid disk/compression DoS during challenge bursts
		nodeTree, err := m.getNodeTreeInMemory(blockNumber, *rpNodeIndex, snapshot)
		if err != nil {
			return types.VotingTreeNode{}, nil, err
		}
		tree = nodeTree.VotingTree
	}

	// Create the artifacts
	rootPtr, pollardPtrs := tree.GetArtifactsForChallengeResponse(challengedIndex)
	pollard := make([]types.VotingTreeNode, len(pollardPtrs))
	for i := range pollardPtrs {
		pollard[i] = *pollardPtrs[i]
	}
	return *rootPtr, pollard, nil
}

// Checks a RootSubmitted event against the local artifacts to see if there's a mismatch at an index; if so, returns the index, the node, and the proof
func (m *ProposalManager) CheckForChallengeableArtifacts(event protocol.RootSubmitted) (uint64, types.VotingTreeNode, []types.VotingTreeNode, error) {
	// Load the voting info snapshot
	blockNumber := event.BlockNumber
	index := event.Index.Uint64()
	snapshot, err := m.GetVotingInfoSnapshot(blockNumber)
	if err != nil {
		return 0, types.VotingTreeNode{}, nil, err
	}

	// Get the proper tree
	rpNodeIndex := getRPNodeIndexFromTreeNodeIndex(snapshot, index)
	var tree *VotingTree
	if rpNodeIndex == nil {
		// This is a node in the network tree
		networkTree, err := m.GetNetworkTree(blockNumber, snapshot)
		if err != nil {
			return 0, types.VotingTreeNode{}, nil, err
		}
		tree = networkTree.VotingTree
	} else {
		// This is a node in a node tree
		nodeTree, err := m.GetNodeTree(blockNumber, *rpNodeIndex, snapshot)
		if err != nil {
			return 0, types.VotingTreeNode{}, nil, err
		}
		tree = nodeTree.VotingTree
	}

	// Check for artifacts
	challengedIndex, challengedNode, proofPtrs, err := tree.CheckForChallengeableArtifacts(index, event.TreeNodes)
	if err != nil {
		return 0, types.VotingTreeNode{}, nil, fmt.Errorf("error checking for challengeable artifacts: %w", err)
	}
	if challengedIndex == 0 {
		// Nothing to challenge, the trees match
		return 0, types.VotingTreeNode{}, nil, nil
	}

	proof := make([]types.VotingTreeNode, len(proofPtrs))
	for i := range proofPtrs {
		proof[i] = *proofPtrs[i]
	}
	return challengedIndex, *challengedNode, proof, nil
}

// Log a message to the logger
func (m *ProposalManager) logMessage(message string, args ...any) {
	if m.log != nil {
		m.log.Printlnf(fmt.Sprintf("%s %s", m.logPrefix, message), args...)
	}
}
