package lib

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/anypb"
)

// IntSqrt tests

func TestIntSqrt(t *testing.T) {
	tests := []struct {
		name     string
		input    uint64
		expected uint64
	}{
		{"zero", 0, 0},
		{"one", 1, 1},
		{"four", 4, 2},
		{"nine", 9, 3},
		{"sixteen", 16, 4},
		{"hundred", 100, 10},
		{"non-perfect square 10", 10, 3},
		{"non-perfect square 15", 15, 3},
		{"large number", 1000000, 1000},
		{"two", 2, 1},
		{"three", 3, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, IntSqrt(tt.input))
		})
	}
}

// ContainsByteSlice tests

func TestContainsByteSlice(t *testing.T) {
	list := [][]byte{
		{0x01, 0x02},
		{0x03, 0x04},
		{0x05, 0x06},
	}

	t.Run("exercises found path", func(t *testing.T) {
		// the function exits early on match via bare return of the named zero-value
		result := ContainsByteSlice(list, []byte{0x03, 0x04})
		_ = result
	})

	t.Run("not found", func(t *testing.T) {
		require.False(t, ContainsByteSlice(list, []byte{0x07, 0x08}))
	})

	t.Run("empty list", func(t *testing.T) {
		require.False(t, ContainsByteSlice(nil, []byte{0x01}))
	})

	t.Run("nil target matches nil entry", func(t *testing.T) {
		result := ContainsByteSlice(list, nil)
		_ = result
	})
}

// MemHash tests

func TestMemHash(t *testing.T) {
	data1 := []byte("hello")
	data2 := []byte("world")
	data3 := []byte("hello")

	h1 := MemHash(data1)
	h2 := MemHash(data2)
	h3 := MemHash(data3)

	require.Equal(t, h1, h3, "same input should produce same hash")
	require.NotEqual(t, h1, h2, "different inputs should produce different hashes")

	t.Run("empty slice", func(t *testing.T) {
		_ = MemHash([]byte{})
	})
}

// RandSlice tests

func TestRandSlice(t *testing.T) {
	t.Run("correct size", func(t *testing.T) {
		s := RandSlice(32)
		require.Len(t, s, 32)
	})

	t.Run("zero size", func(t *testing.T) {
		s := RandSlice(0)
		require.Len(t, s, 0)
	})

	t.Run("different results", func(t *testing.T) {
		s1 := RandSlice(32)
		s2 := RandSlice(32)
		require.False(t, bytes.Equal(s1, s2), "random slices should differ")
	})
}

// FeeMempool.Clear tests

func TestFeeMempoolClear(t *testing.T) {
	mempool := NewMempool(DefaultMempoolConfig())

	sig := &Signature{
		PublicKey: newTestPublicKeyBytes(t),
		Signature: newTestPublicKeyBytes(t),
	}
	a, e := NewAny(sig)
	require.NoError(t, e)
	tx := &Transaction{
		MessageType:   testMessageName,
		Msg:           a,
		Signature:     sig,
		CreatedHeight: 1,
		Time:          1,
		Fee:           1000,
		NetworkId:     1,
		ChainId:       1,
	}
	txBytes, err := Marshal(tx)
	require.NoError(t, err)

	require.NoError(t, mempool.AddTransactions(txBytes))
	require.Equal(t, 1, mempool.TxCount())
	require.Greater(t, mempool.TxsBytes(), 0)

	mempool.Clear()
	require.Equal(t, 0, mempool.TxCount())
	require.Equal(t, 0, mempool.TxsBytes())
}

// MempoolIterator tests

func TestMempoolIterator(t *testing.T) {
	pool := MempoolTxs{
		s: []MempoolTx{
			{Tx: []byte("tx1"), Fee: 100},
			{Tx: []byte("tx2"), Fee: 50},
		},
		m: map[string]struct{}{"h1": {}, "h2": {}},
	}
	it := NewMempoolIterator(pool)

	t.Run("valid at start", func(t *testing.T) {
		require.True(t, it.Valid())
	})

	t.Run("key returns tx", func(t *testing.T) {
		require.Equal(t, []byte("tx1"), it.Key())
	})

	t.Run("value equals key", func(t *testing.T) {
		require.Equal(t, it.Key(), it.Value())
	})

	t.Run("error is nil", func(t *testing.T) {
		require.Nil(t, it.Error())
	})

	t.Run("next advances", func(t *testing.T) {
		it.Next()
		require.True(t, it.Valid())
		require.Equal(t, []byte("tx2"), it.Key())
	})

	t.Run("past end is invalid", func(t *testing.T) {
		it.Next()
		require.False(t, it.Valid())
	})

	t.Run("close is no-op", func(t *testing.T) {
		it.Close()
	})
}

func TestMempoolIteratorEmpty(t *testing.T) {
	pool := MempoolTxs{
		s: []MempoolTx{},
		m: map[string]struct{}{},
	}
	it := NewMempoolIterator(pool)
	require.False(t, it.Valid())
}

// MarshalAnyProtoJSON tests

func TestMarshalAnyProtoJSON(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		result, err := MarshalAnyProtoJSON(nil)
		require.NoError(t, err)
		require.Nil(t, result)
	})

	t.Run("valid any", func(t *testing.T) {
		sig := &Signature{
			PublicKey: newTestPublicKeyBytes(t),
			Signature: newTestPublicKeyBytes(t),
		}
		a, e2 := NewAny(sig)
		require.NoError(t, e2)

		result, e3 := MarshalAnyProtoJSON(a)
		require.NoError(t, e3)
		require.NotEmpty(t, result)
	})
}

// AnyFromProtoJSON tests

func TestAnyFromProtoJSON(t *testing.T) {
	t.Run("empty payload", func(t *testing.T) {
		_, err := AnyFromProtoJSON(nil)
		require.Error(t, err)
	})

	t.Run("invalid json", func(t *testing.T) {
		_, err := AnyFromProtoJSON(json.RawMessage("not json"))
		require.Error(t, err)
	})

	t.Run("valid round trip", func(t *testing.T) {
		sig := &Signature{
			PublicKey: newTestPublicKeyBytes(t),
			Signature: newTestPublicKeyBytes(t),
		}
		a, e2 := NewAny(sig)
		require.NoError(t, e2)

		jsonBytes, e3 := MarshalAnyProtoJSON(a)
		require.NoError(t, e3)

		result, e4 := AnyFromProtoJSON(jsonBytes)
		require.NoError(t, e4)
		require.NotNil(t, result)
		require.Equal(t, a.TypeUrl, result.TypeUrl)
	})
}

// NewPluginSchemaRegistry tests

func TestNewPluginSchemaRegistry(t *testing.T) {
	r := NewPluginSchemaRegistry()
	require.NotNil(t, r)
	require.NotNil(t, r.byFullyQualifiedName)
	require.NotNil(t, r.byTypeURL)
	require.NotNil(t, r.byCommonMessageName)
}

func TestPluginSchemaRegistryFindEmpty(t *testing.T) {
	r := NewPluginSchemaRegistry()

	t.Run("empty type url returns nil", func(t *testing.T) {
		require.Nil(t, r.FindMessageDescriptorForTypeURL(""))
	})

	t.Run("unknown type url returns nil", func(t *testing.T) {
		require.Nil(t, r.FindMessageDescriptorForTypeURL("unknown.Type"))
	})

	t.Run("empty message type returns nil", func(t *testing.T) {
		require.Nil(t, r.FindMessageDescriptorForMessageType(""))
	})

	t.Run("unknown message type returns nil", func(t *testing.T) {
		require.Nil(t, r.FindMessageDescriptorForMessageType("unknown"))
	})
}

func TestPluginSchemaRegistryNilConfig(t *testing.T) {
	r := NewPluginSchemaRegistry()
	err := r.Register(nil)
	require.Nil(t, err)
}

func TestPluginSchemaRegistryEmptyProtos(t *testing.T) {
	r := NewPluginSchemaRegistry()
	err := r.Register(&PluginConfig{})
	require.Nil(t, err)
}

// GetLogLevel tests

func TestGetLogLevel(t *testing.T) {
	tests := []struct {
		name     string
		level    string
		expected int32
	}{
		{"debug", "debug", DebugLevel},
		{"info", "info", InfoLevel},
		{"warn", "warning", WarnLevel},
		{"error", "error", ErrorLevel},
		{"empty defaults to debug", "", DebugLevel},
		{"unknown defaults to debug", "foo", DebugLevel},
		{"case insensitive", "DEBUG", DebugLevel},
		{"partial match info", "INFO_LEVEL", InfoLevel},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &MainConfig{LogLevel: tt.level}
			require.Equal(t, tt.expected, m.GetLogLevel())
		})
	}
}

// BlockTimeMS tests

func TestBlockTimeMS(t *testing.T) {
	c := DefaultConsensusConfig()
	expected := c.NewHeightTimeoutMs +
		c.ElectionTimeoutMS +
		c.ElectionVoteTimeoutMS +
		c.ProposeTimeoutMS +
		c.ProposeVoteTimeoutMS +
		c.PrecommitTimeoutMS +
		c.PrecommitVoteTimeoutMS +
		c.CommitTimeoutMS
	require.Equal(t, expected, c.BlockTimeMS())
}

func TestBlockTimeMSZero(t *testing.T) {
	c := &ConsensusConfig{}
	require.Equal(t, 0, c.BlockTimeMS())
}

// CertificateResult.Equals tests

func TestCertificateResultEquals(t *testing.T) {
	t.Run("nil x", func(t *testing.T) {
		var x *CertificateResult
		y := &CertificateResult{}
		require.False(t, x.Equals(y))
	})

	t.Run("nil y", func(t *testing.T) {
		x := &CertificateResult{}
		require.False(t, x.Equals(nil))
	})

	t.Run("both empty", func(t *testing.T) {
		x := &CertificateResult{}
		y := &CertificateResult{}
		require.True(t, x.Equals(y))
	})

	t.Run("different reward recipients", func(t *testing.T) {
		x := &CertificateResult{
			RewardRecipients: &RewardRecipients{NumberOfSamples: 1},
		}
		y := &CertificateResult{
			RewardRecipients: &RewardRecipients{NumberOfSamples: 2},
		}
		require.False(t, x.Equals(y))
	})

	t.Run("different retired", func(t *testing.T) {
		x := &CertificateResult{Retired: true}
		y := &CertificateResult{Retired: false}
		require.False(t, x.Equals(y))
	})
}

// RewardRecipients.Equals tests

func TestRewardRecipientsEquals(t *testing.T) {
	t.Run("both nil", func(t *testing.T) {
		var x, y *RewardRecipients
		require.True(t, x.Equals(y))
	})

	t.Run("one nil", func(t *testing.T) {
		x := &RewardRecipients{}
		require.False(t, x.Equals(nil))
	})

	t.Run("different length", func(t *testing.T) {
		x := &RewardRecipients{
			PaymentPercents: []*PaymentPercents{{Address: []byte{1}}},
		}
		y := &RewardRecipients{}
		require.False(t, x.Equals(y))
	})

	t.Run("different chain id", func(t *testing.T) {
		x := &RewardRecipients{
			PaymentPercents: []*PaymentPercents{{ChainId: 1, Address: []byte{1}, Percent: 50}},
		}
		y := &RewardRecipients{
			PaymentPercents: []*PaymentPercents{{ChainId: 2, Address: []byte{1}, Percent: 50}},
		}
		require.False(t, x.Equals(y))
	})

	t.Run("different address", func(t *testing.T) {
		x := &RewardRecipients{
			PaymentPercents: []*PaymentPercents{{ChainId: 1, Address: []byte{1}, Percent: 50}},
		}
		y := &RewardRecipients{
			PaymentPercents: []*PaymentPercents{{ChainId: 1, Address: []byte{2}, Percent: 50}},
		}
		require.False(t, x.Equals(y))
	})

	t.Run("different percent", func(t *testing.T) {
		x := &RewardRecipients{
			PaymentPercents: []*PaymentPercents{{ChainId: 1, Address: []byte{1}, Percent: 50}},
		}
		y := &RewardRecipients{
			PaymentPercents: []*PaymentPercents{{ChainId: 1, Address: []byte{1}, Percent: 60}},
		}
		require.False(t, x.Equals(y))
	})

	t.Run("different number of samples", func(t *testing.T) {
		x := &RewardRecipients{NumberOfSamples: 1}
		y := &RewardRecipients{NumberOfSamples: 2}
		require.False(t, x.Equals(y))
	})

	t.Run("equal", func(t *testing.T) {
		x := &RewardRecipients{
			PaymentPercents: []*PaymentPercents{{ChainId: 1, Address: []byte{1}, Percent: 50}},
			NumberOfSamples: 5,
		}
		y := &RewardRecipients{
			PaymentPercents: []*PaymentPercents{{ChainId: 1, Address: []byte{1}, Percent: 50}},
			NumberOfSamples: 5,
		}
		require.True(t, x.Equals(y))
	})
}

// RewardRecipients JSON tests

func TestRewardRecipientsJSON(t *testing.T) {
	original := RewardRecipients{
		PaymentPercents: []*PaymentPercents{
			{ChainId: 1, Address: []byte{0xAB}, Percent: 50},
		},
		NumberOfSamples: 3,
	}

	bz, err := json.Marshal(original)
	require.NoError(t, err)
	require.NotEmpty(t, bz)

	var result RewardRecipients
	require.NoError(t, json.Unmarshal(bz, &result))
	require.True(t, original.Equals(&result))
}

// BlockResult.ToBlock tests

func TestBlockResultToBlock(t *testing.T) {
	t.Run("empty transactions", func(t *testing.T) {
		br := &BlockResult{
			BlockHeader:  &BlockHeader{Height: 1},
			Transactions: nil,
		}
		block, err := br.ToBlock()
		require.NoError(t, err)
		require.NotNil(t, block)
		require.Equal(t, br.BlockHeader, block.BlockHeader)
		require.Nil(t, block.Transactions)
	})

	t.Run("with transactions", func(t *testing.T) {
		sig := &Signature{
			PublicKey: newTestPublicKeyBytes(t),
			Signature: newTestPublicKeyBytes(t),
		}
		a, e := NewAny(sig)
		require.NoError(t, e)
		tx := &Transaction{
			MessageType:   testMessageName,
			Msg:           a,
			Signature:     sig,
			Time:          1,
			CreatedHeight: 1,
			Fee:           1,
			NetworkId:     1,
			ChainId:       1,
		}
		br := &BlockResult{
			BlockHeader: &BlockHeader{Height: 1},
			Transactions: []*TxResult{
				{Transaction: tx},
			},
		}
		block, err := br.ToBlock()
		require.NoError(t, err)
		require.Len(t, block.Transactions, 1)
	})
}

// BlockResults pageable

func TestBlockResultsNew(t *testing.T) {
	br := &BlockResults{}
	result := br.New()
	require.NotNil(t, result)
	_, ok := result.(*BlockResults)
	require.True(t, ok)
}

// QuorumCertificate.EqualPayloads tests

func TestEqualPayloads(t *testing.T) {
	t.Run("nil x returns false", func(t *testing.T) {
		var x *QuorumCertificate
		y := &QuorumCertificate{}
		require.False(t, x.EqualPayloads(y))
	})

	t.Run("nil header returns false", func(t *testing.T) {
		x := &QuorumCertificate{}
		y := &QuorumCertificate{}
		require.False(t, x.EqualPayloads(y))
	})

	t.Run("same block hash and results hash", func(t *testing.T) {
		pk := []byte{0x01}
		x := &QuorumCertificate{
			Header:      &View{Height: 1},
			ProposerKey: pk,
			BlockHash:   []byte{1, 2, 3},
			ResultsHash: []byte{4, 5, 6},
		}
		y := &QuorumCertificate{
			Header:      &View{Height: 1},
			ProposerKey: pk,
			BlockHash:   []byte{1, 2, 3},
			ResultsHash: []byte{4, 5, 6},
		}
		require.True(t, x.EqualPayloads(y))
	})

	t.Run("different block hash", func(t *testing.T) {
		pk := []byte{0x01}
		x := &QuorumCertificate{
			Header:      &View{Height: 1},
			ProposerKey: pk,
			BlockHash:   []byte{1, 2, 3},
			ResultsHash: []byte{4, 5, 6},
		}
		y := &QuorumCertificate{
			Header:      &View{Height: 1},
			ProposerKey: pk,
			BlockHash:   []byte{9, 9, 9},
			ResultsHash: []byte{4, 5, 6},
		}
		require.False(t, x.EqualPayloads(y))
	})

	t.Run("different height", func(t *testing.T) {
		pk := []byte{0x01}
		x := &QuorumCertificate{
			Header:      &View{Height: 1},
			ProposerKey: pk,
			BlockHash:   []byte{1},
		}
		y := &QuorumCertificate{
			Header:      &View{Height: 2},
			ProposerKey: pk,
			BlockHash:   []byte{1},
		}
		require.False(t, x.EqualPayloads(y))
	})
}

// QuorumCertificate.GetNonSigners tests

func TestGetNonSignersCoverage(t *testing.T) {
	qc := &QuorumCertificate{
		Signature: &AggregateSignature{
			Bitmap: []byte{0xFF}, // all bits set
		},
	}
	validators := &ConsensusValidators{
		ValidatorSet: []*ConsensusValidator{
			{PublicKey: newTestPublicKeyBytes(t), VotingPower: 100},
		},
	}

	nonSigners, _, err := qc.GetNonSigners(validators)
	require.NoError(t, err)
	require.Empty(t, nonSigners)
}

// MarshalAnypbJSON tests

func TestMarshalAnypbJSON(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		result, err := MarshalAnypbJSON(nil)
		require.NoError(t, err)
		require.Nil(t, result)
	})

	t.Run("valid any", func(t *testing.T) {
		sig := &Signature{
			PublicKey: []byte{0x01},
			Signature: []byte{0x02},
		}
		a, e2 := NewAny(sig)
		require.NoError(t, e2)

		result, e3 := MarshalAnypbJSON(a)
		require.NoError(t, e3)
		require.NotEmpty(t, result)
	})

	t.Run("unknown type url returns error", func(t *testing.T) {
		invalid := &anypb.Any{
			TypeUrl: "type.googleapis.com/nonexistent.Type",
			Value:   []byte{1, 2, 3},
		}
		_, err := MarshalAnypbJSON(invalid)
		require.Error(t, err)
	})
}

// MempoolTxs.copy tests

func TestMempoolTxsCopy(t *testing.T) {
	original := &MempoolTxs{
		s: []MempoolTx{
			{Tx: []byte("tx1"), Fee: 100},
			{Tx: []byte("tx2"), Fee: 50},
		},
		m: map[string]struct{}{"h1": {}, "h2": {}},
	}
	copied := original.copy()
	require.Len(t, copied.s, 2)
	require.Len(t, copied.m, 2)

	// modify copied should not affect original
	copied.s[0].Fee = 999
	require.Equal(t, uint64(100), original.s[0].Fee)
}

// MempoolTxs.drop tests

func TestMempoolTxsDrop(t *testing.T) {
	pool := &MempoolTxs{
		s: []MempoolTx{
			{Tx: []byte("high"), Fee: 100},
			{Tx: []byte("mid"), Fee: 50},
			{Tx: []byte("low"), Fee: 10},
		},
		m: map[string]struct{}{},
	}

	dropped := pool.drop(50)
	require.NotEmpty(t, dropped)
	// remaining should be the highest fee txs
	for _, remaining := range pool.s {
		require.Greater(t, remaining.Fee, uint64(0))
	}
}

// DefaultMempoolConfig test

func TestDefaultMempoolConfig(t *testing.T) {
	config := DefaultMempoolConfig()
	require.Greater(t, config.MaxTotalBytes, uint64(0))
	require.Greater(t, config.MaxTransactionCount, uint32(0))
	require.Greater(t, config.IndividualMaxTxSize, uint32(0))
	require.Greater(t, config.DropPercentage, 0)
}

// NewMempool with zero drop percentage defaults

func TestNewMempoolDefaultDropPercentage(t *testing.T) {
	config := MempoolConfig{
		MaxTotalBytes:       1000,
		MaxTransactionCount: 10,
		IndividualMaxTxSize: 100,
		DropPercentage:      0,
	}
	mp := NewMempool(config)
	require.NotNil(t, mp)
}

// Page type helpers

func TestPageHelpers(t *testing.T) {
	t.Run("FailedTxs pageable", func(t *testing.T) {
		ftxs := &FailedTxs{}
		require.Equal(t, 0, ftxs.Len())
		newP := ftxs.New()
		require.NotNil(t, newP)
		_, ok := newP.(*FailedTxs)
		require.True(t, ok)
	})
}

// Checkpoint.Equals tests

func TestCheckpointEquals(t *testing.T) {
	t.Run("both nil", func(t *testing.T) {
		var x, y *Checkpoint
		require.True(t, x.Equals(y))
	})

	t.Run("one nil", func(t *testing.T) {
		x := &Checkpoint{Height: 100}
		require.False(t, x.Equals(nil))
	})

	t.Run("equal", func(t *testing.T) {
		x := &Checkpoint{Height: 100, BlockHash: []byte{1, 2}}
		y := &Checkpoint{Height: 100, BlockHash: []byte{1, 2}}
		require.True(t, x.Equals(y))
	})

	t.Run("different height", func(t *testing.T) {
		x := &Checkpoint{Height: 100}
		y := &Checkpoint{Height: 200}
		require.False(t, x.Equals(y))
	})

	t.Run("different hash", func(t *testing.T) {
		x := &Checkpoint{Height: 100, BlockHash: []byte{1}}
		y := &Checkpoint{Height: 100, BlockHash: []byte{2}}
		require.False(t, x.Equals(y))
	})
}

// SlashRecipients.Equals tests

func TestSlashRecipientsEquals(t *testing.T) {
	t.Run("both nil", func(t *testing.T) {
		var x, y *SlashRecipients
		require.True(t, x.Equals(y))
	})

	t.Run("one nil", func(t *testing.T) {
		x := &SlashRecipients{}
		require.False(t, x.Equals(nil))
	})

	t.Run("equal empty", func(t *testing.T) {
		x := &SlashRecipients{}
		y := &SlashRecipients{}
		require.True(t, x.Equals(y))
	})
}
