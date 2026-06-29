package controller

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/canopy-network/canopy/bft"
	"github.com/canopy-network/canopy/lib"
	"github.com/canopy-network/canopy/p2p"
	"github.com/stretchr/testify/require"
)

func TestGetRandomAllowedPeer(t *testing.T) {
	tests := []struct {
		name          string
		peers         []string
		maxPerReq     int
		maxReqs       int
		expectedEmpty bool
	}{
		{
			name:          "no peers",
			peers:         []string{},
			maxPerReq:     10,
			maxReqs:       100,
			expectedEmpty: true,
		},
		{
			name:          "single peer allowed",
			peers:         []string{"peer1"},
			maxPerReq:     10,
			maxReqs:       100,
			expectedEmpty: false,
		},
		{
			name:          "all peers rate-limited per requester",
			peers:         []string{"peer1", "peer2"},
			maxPerReq:     0,
			maxReqs:       100,
			expectedEmpty: true,
		},
		{
			name:          "all peers blocked globally",
			peers:         []string{"peer1"},
			maxPerReq:     10,
			maxReqs:       0,
			expectedEmpty: true,
		},
		{
			name:          "empty string peer is skipped",
			peers:         []string{""},
			maxPerReq:     10,
			maxReqs:       100,
			expectedEmpty: true,
		},
		{
			name:          "mix of empty and valid peers",
			peers:         []string{"", "peer1", ""},
			maxPerReq:     10,
			maxReqs:       100,
			expectedEmpty: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := lib.NewLimiter(tt.maxPerReq, tt.maxReqs, 60, "TEST", lib.NewDefaultLogger())
			got := getRandomAllowedPeer(tt.peers, l)
			if tt.expectedEmpty {
				require.Empty(t, got)
			} else {
				require.NotEmpty(t, got)
				require.Contains(t, tt.peers, got)
			}
		})
	}
}

func TestGetRandomAllowedPeerRandomization(t *testing.T) {
	peers := []string{"a", "b", "c", "d", "e"}
	l := lib.NewLimiter(100, 1000, 60, "TEST", lib.NewDefaultLogger())
	counts := make(map[string]int)
	for i := 0; i < 100; i++ {
		got := getRandomAllowedPeer(peers, l)
		counts[got]++
	}
	for _, p := range peers {
		require.Greater(t, counts[p], 0, "peer %s was never selected", p)
	}
}

func TestCheckpointFromFile(t *testing.T) {
	tests := []struct {
		name        string
		checkpoints map[uint64]map[uint64]lib.HexBytes
		height      uint64
		chainId     uint64
		expected    lib.HexBytes
	}{
		{
			name:        "nil checkpoints",
			checkpoints: nil,
			height:      100,
			chainId:     1,
			expected:    nil,
		},
		{
			name: "chain not found",
			checkpoints: map[uint64]map[uint64]lib.HexBytes{
				2: {100: []byte{0x01}},
			},
			height:   100,
			chainId:  1,
			expected: nil,
		},
		{
			name: "height not found",
			checkpoints: map[uint64]map[uint64]lib.HexBytes{
				1: {200: []byte{0x01}},
			},
			height:   100,
			chainId:  1,
			expected: nil,
		},
		{
			name: "found",
			checkpoints: map[uint64]map[uint64]lib.HexBytes{
				1: {100: []byte{0xAB, 0xCD}},
			},
			height:   100,
			chainId:  1,
			expected: lib.HexBytes{0xAB, 0xCD},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Controller{checkpoints: tt.checkpoints}
			got := c.checkpointFromFile(tt.height, tt.chainId)
			require.Equal(t, tt.expected, got)
		})
	}
}

func TestLoadCheckpointsFile(t *testing.T) {
	t.Run("file does not exist", func(t *testing.T) {
		dir := t.TempDir()
		c := &Controller{
			Config: lib.Config{StoreConfig: lib.StoreConfig{DataDirPath: dir}},
			log:    lib.NewDefaultLogger(),
		}
		c.loadCheckpointsFile()
		require.Nil(t, c.checkpoints)
	})

	t.Run("valid checkpoints file", func(t *testing.T) {
		dir := t.TempDir()
		data := map[string]map[string]string{
			"1": {"100": "abcd"},
		}
		bz, err := json.Marshal(data)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(dir, "checkpoints.json"), bz, 0644))

		c := &Controller{
			Config: lib.Config{StoreConfig: lib.StoreConfig{DataDirPath: dir}},
			log:    lib.NewDefaultLogger(),
		}
		c.loadCheckpointsFile()
		require.NotNil(t, c.checkpoints)
	})

	t.Run("invalid json", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "checkpoints.json"), []byte("not json"), 0644))

		c := &Controller{
			Config: lib.Config{StoreConfig: lib.StoreConfig{DataDirPath: dir}},
			log:    lib.NewDefaultLogger(),
		}
		c.loadCheckpointsFile()
		require.Nil(t, c.checkpoints)
	})
}

func TestCalculateCheckpoint(t *testing.T) {
	c := &Controller{log: lib.NewDefaultLogger()}

	t.Run("checkpoint height", func(t *testing.T) {
		blockResult := &lib.BlockResult{
			BlockHeader: &lib.BlockHeader{Height: 100, Hash: []byte{0x01, 0x02}},
		}
		results := &lib.CertificateResult{}
		c.CalculateCheckpoint(blockResult, results)
		require.NotNil(t, results.Checkpoint)
		require.Equal(t, uint64(100), results.Checkpoint.Height)
		require.Equal(t, lib.HexBytes{0x01, 0x02}, lib.HexBytes(results.Checkpoint.BlockHash))
	})

	t.Run("non-checkpoint height", func(t *testing.T) {
		blockResult := &lib.BlockResult{
			BlockHeader: &lib.BlockHeader{Height: 101, Hash: []byte{0x01, 0x02}},
		}
		results := &lib.CertificateResult{}
		c.CalculateCheckpoint(blockResult, results)
		require.Nil(t, results.Checkpoint)
	})

	t.Run("height zero", func(t *testing.T) {
		blockResult := &lib.BlockResult{
			BlockHeader: &lib.BlockHeader{Height: 0, Hash: []byte{0x01}},
		}
		results := &lib.CertificateResult{}
		c.CalculateCheckpoint(blockResult, results)
		require.NotNil(t, results.Checkpoint)
	})

	t.Run("height 200", func(t *testing.T) {
		blockResult := &lib.BlockResult{
			BlockHeader: &lib.BlockHeader{Height: 200, Hash: []byte{0xAA}},
		}
		results := &lib.CertificateResult{}
		c.CalculateCheckpoint(blockResult, results)
		require.NotNil(t, results.Checkpoint)
		require.Equal(t, uint64(200), results.Checkpoint.Height)
	})

	t.Run("height 300", func(t *testing.T) {
		blockResult := &lib.BlockResult{
			BlockHeader: &lib.BlockHeader{Height: 300, Hash: []byte{0xBB}},
		}
		results := &lib.CertificateResult{}
		c.CalculateCheckpoint(blockResult, results)
		require.NotNil(t, results.Checkpoint)
	})

	t.Run("height 99 - not checkpoint", func(t *testing.T) {
		blockResult := &lib.BlockResult{
			BlockHeader: &lib.BlockHeader{Height: 99, Hash: []byte{0xCC}},
		}
		results := &lib.CertificateResult{}
		c.CalculateCheckpoint(blockResult, results)
		require.Nil(t, results.Checkpoint)
	})
}

func TestAddPaymentPercentHelper(t *testing.T) {
	c := &Controller{
		Config: lib.Config{MainConfig: lib.MainConfig{ChainId: 2}},
		log:    lib.NewDefaultLogger(),
	}

	t.Run("zero cut is not added", func(t *testing.T) {
		results := &lib.CertificateResult{
			RewardRecipients: &lib.RewardRecipients{},
		}
		winner := &lib.LotteryWinner{Winner: []byte{0x01}, Cut: 0}
		c.addPaymentPercent(winner, results, 1)
		require.Empty(t, results.RewardRecipients.PaymentPercents)
	})

	t.Run("new recipient is added", func(t *testing.T) {
		results := &lib.CertificateResult{
			RewardRecipients: &lib.RewardRecipients{},
		}
		winner := &lib.LotteryWinner{Winner: []byte{0x01}, Cut: 50}
		c.addPaymentPercent(winner, results, 1)
		require.Len(t, results.RewardRecipients.PaymentPercents, 1)
		require.Equal(t, uint64(50), results.RewardRecipients.PaymentPercents[0].Percent)
		require.Equal(t, uint64(1), results.RewardRecipients.PaymentPercents[0].ChainId)
	})

	t.Run("existing recipient gets updated", func(t *testing.T) {
		results := &lib.CertificateResult{
			RewardRecipients: &lib.RewardRecipients{
				PaymentPercents: []*lib.PaymentPercents{
					{Address: []byte{0x01}, Percent: 30, ChainId: 1},
				},
			},
		}
		winner := &lib.LotteryWinner{Winner: []byte{0x01}, Cut: 20}
		c.addPaymentPercent(winner, results, 1)
		require.Len(t, results.RewardRecipients.PaymentPercents, 1)
		require.Equal(t, uint64(50), results.RewardRecipients.PaymentPercents[0].Percent)
	})

	t.Run("different chain id creates new entry", func(t *testing.T) {
		results := &lib.CertificateResult{
			RewardRecipients: &lib.RewardRecipients{
				PaymentPercents: []*lib.PaymentPercents{
					{Address: []byte{0x01}, Percent: 30, ChainId: 1},
				},
			},
		}
		winner := &lib.LotteryWinner{Winner: []byte{0x01}, Cut: 20}
		c.addPaymentPercent(winner, results, 2)
		require.Len(t, results.RewardRecipients.PaymentPercents, 2)
	})
}

func TestAddRewardRecipient(t *testing.T) {
	c := &Controller{
		Config: lib.Config{MainConfig: lib.MainConfig{ChainId: 2}},
		log:    lib.NewDefaultLogger(),
	}

	t.Run("nil recipient", func(t *testing.T) {
		results := &lib.CertificateResult{
			RewardRecipients: &lib.RewardRecipients{},
		}
		proposer := &lib.LotteryWinner{Winner: []byte{0x01}, Cut: 100}
		c.AddRewardRecipient(proposer, nil, results, true, 1)
		require.Equal(t, uint64(100), proposer.Cut)
		require.Empty(t, results.RewardRecipients.PaymentPercents)
	})

	t.Run("empty winner address", func(t *testing.T) {
		results := &lib.CertificateResult{
			RewardRecipients: &lib.RewardRecipients{},
		}
		proposer := &lib.LotteryWinner{Winner: []byte{0x01}, Cut: 100}
		toAdd := &lib.LotteryWinner{Winner: []byte{}, Cut: 10}
		c.AddRewardRecipient(proposer, toAdd, results, true, 1)
		require.Equal(t, uint64(100), proposer.Cut)
	})

	t.Run("underflow protection", func(t *testing.T) {
		results := &lib.CertificateResult{
			RewardRecipients: &lib.RewardRecipients{},
		}
		proposer := &lib.LotteryWinner{Winner: []byte{0x01}, Cut: 5}
		toAdd := &lib.LotteryWinner{Winner: []byte{0x02}, Cut: 10}
		c.AddRewardRecipient(proposer, toAdd, results, true, 1)
		require.Equal(t, uint64(5), proposer.Cut)
		require.Empty(t, results.RewardRecipients.PaymentPercents)
	})

	t.Run("valid addition", func(t *testing.T) {
		results := &lib.CertificateResult{
			RewardRecipients: &lib.RewardRecipients{},
		}
		proposer := &lib.LotteryWinner{Winner: []byte{0x01}, Cut: 100}
		toAdd := &lib.LotteryWinner{Winner: []byte{0x02}, Cut: 30}
		c.AddRewardRecipient(proposer, toAdd, results, true, 1)
		require.Equal(t, uint64(70), proposer.Cut)
		require.Len(t, results.RewardRecipients.PaymentPercents, 1)
		require.Equal(t, uint64(30), results.RewardRecipients.PaymentPercents[0].Percent)
	})
}

func TestAddPaymentPercentOwnRoot(t *testing.T) {
	c := &Controller{
		Config: lib.Config{MainConfig: lib.MainConfig{ChainId: 2}},
		log:    lib.NewDefaultLogger(),
	}

	t.Run("is own root - single entry", func(t *testing.T) {
		results := &lib.CertificateResult{
			RewardRecipients: &lib.RewardRecipients{},
		}
		winner := &lib.LotteryWinner{Winner: []byte{0x01}, Cut: 50}
		c.AddPaymentPercent(winner, results, true, 1)
		require.Len(t, results.RewardRecipients.PaymentPercents, 1)
	})

	t.Run("is not own root - dual entry", func(t *testing.T) {
		results := &lib.CertificateResult{
			RewardRecipients: &lib.RewardRecipients{},
		}
		winner := &lib.LotteryWinner{Winner: []byte{0x01}, Cut: 50}
		c.AddPaymentPercent(winner, results, false, 1)
		require.Len(t, results.RewardRecipients.PaymentPercents, 2)
		chainIds := []uint64{
			results.RewardRecipients.PaymentPercents[0].ChainId,
			results.RewardRecipients.PaymentPercents[1].ChainId,
		}
		require.Contains(t, chainIds, uint64(1))
		require.Contains(t, chainIds, uint64(2))
	})
}

func TestNormalizeTxHashCoverage(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"ABCDEF", "abcdef"},
		{"0xABCDEF", "abcdef"},
		{"0x1234", "1234"},
		{"1234", "1234"},
		{"", ""},
		{"0x", ""},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			require.Equal(t, tt.expected, normalizeTxHash(tt.input))
		})
	}
}

func TestShouldGossip(t *testing.T) {
	selfPubKey := []byte{0x01, 0x02}
	otherPubKey := []byte{0x03, 0x04}

	newP2PWithGossip := func(gossipMode bool) *p2p.P2P {
		pp := &p2p.P2P{}
		pp.SetGossipMode(gossipMode)
		return pp
	}

	tests := []struct {
		name         string
		gossipMode   bool
		msg          *bft.Message
		expectedGoss bool
		expectedExit bool
	}{
		{
			name:         "gossip disabled",
			gossipMode:   false,
			msg:          &bft.Message{Header: &lib.View{Phase: lib.Phase_ELECTION}},
			expectedGoss: false,
			expectedExit: false,
		},
		{
			name:         "proposer message",
			gossipMode:   true,
			msg:          &bft.Message{Header: &lib.View{Phase: lib.Phase_ELECTION}},
			expectedGoss: true,
			expectedExit: false,
		},
		{
			name:       "pacemaker message",
			gossipMode: true,
			msg: &bft.Message{
				Qc: &lib.QuorumCertificate{Header: &lib.View{Phase: lib.Phase_ROUND_INTERRUPT}},
			},
			expectedGoss: true,
			expectedExit: false,
		},
		{
			name:       "replica message - self is proposer",
			gossipMode: true,
			msg: &bft.Message{
				Qc: &lib.QuorumCertificate{
					Header:      &lib.View{Phase: lib.Phase_ELECTION_VOTE},
					ProposerKey: selfPubKey,
				},
			},
			expectedGoss: true,
			expectedExit: false,
		},
		{
			name:       "replica message - self is NOT proposer",
			gossipMode: true,
			msg: &bft.Message{
				Qc: &lib.QuorumCertificate{
					Header:      &lib.View{Phase: lib.Phase_ELECTION_VOTE},
					ProposerKey: otherPubKey,
				},
			},
			expectedGoss: true,
			expectedExit: true,
		},
		{
			name:         "invalid message (no header, no qc)",
			gossipMode:   true,
			msg:          &bft.Message{},
			expectedGoss: false,
			expectedExit: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Controller{
				PublicKey: selfPubKey,
				P2P:      newP2PWithGossip(tt.gossipMode),
			}
			gossip, exit := c.ShouldGossip(tt.msg)
			require.Equal(t, tt.expectedGoss, gossip, "gossip mismatch")
			require.Equal(t, tt.expectedExit, exit, "exit mismatch")
		})
	}
}

func TestApplyTimeouts(t *testing.T) {
	c := &Controller{log: lib.NewDefaultLogger()}

	t.Run("no expired requests", func(t *testing.T) {
		queue := map[uint64]blockSyncRequest{
			1: {timestamp: time.Now(), height: 1},
			2: {timestamp: time.Now(), height: 2},
		}
		expired := c.applyTimeouts(queue)
		require.Empty(t, expired)
		require.Len(t, queue, 2)
	})

	t.Run("some expired requests", func(t *testing.T) {
		oldTime := time.Now().Add(-10 * time.Second)
		queue := map[uint64]blockSyncRequest{
			1: {timestamp: oldTime, height: 1},
			2: {timestamp: time.Now(), height: 2},
			3: {timestamp: oldTime, height: 3},
		}
		expired := c.applyTimeouts(queue)
		require.Len(t, expired, 2)
		require.Len(t, queue, 1)
		_, ok := queue[2]
		require.True(t, ok)
	})

	t.Run("all expired", func(t *testing.T) {
		oldTime := time.Now().Add(-10 * time.Second)
		queue := map[uint64]blockSyncRequest{
			1: {timestamp: oldTime, height: 1},
		}
		expired := c.applyTimeouts(queue)
		require.Len(t, expired, 1)
		require.Empty(t, queue)
	})

	t.Run("empty queue", func(t *testing.T) {
		queue := map[uint64]blockSyncRequest{}
		expired := c.applyTimeouts(queue)
		require.Empty(t, expired)
	})
}

func TestGetPendingTxByHashNilMempool(t *testing.T) {
	c := &Controller{
		Mempool: nil,
		Mutex:   &sync.Mutex{},
	}
	tx, found := c.GetPendingTxByHash("abc")
	require.False(t, found)
	require.Nil(t, tx)
}

func TestGetPendingTxByHashSkipsNilEntries(t *testing.T) {
	c := &Controller{
		Mempool: &Mempool{
			cachedResults: lib.TxResults{nil, &lib.TxResult{TxHash: "abc"}},
		},
		Mutex: &sync.Mutex{},
	}
	tx, found := c.GetPendingTxByHash("abc")
	require.True(t, found)
	require.NotNil(t, tx)
}

func TestSyncingAtomicBool(t *testing.T) {
	c := &Controller{isSyncing: &atomic.Bool{}}
	require.False(t, c.Syncing().Load())
	c.isSyncing.Store(true)
	require.True(t, c.Syncing().Load())
}

func TestCheckpointFrequency(t *testing.T) {
	require.Equal(t, 100, CheckpointFrequency)
}
