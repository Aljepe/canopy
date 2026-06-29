package codec

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
)

func TestMarshalUnmarshal(t *testing.T) {
	p := &Protobuf{}
	original := &Test{I: 42}

	bz, err := p.Marshal(original)
	require.NoError(t, err)
	require.NotEmpty(t, bz)

	result := &Test{}
	require.NoError(t, p.Unmarshal(bz, result))
	require.Equal(t, uint64(42), result.I)
}

func TestMarshalZeroValue(t *testing.T) {
	p := &Protobuf{}
	original := &Test{I: 0}

	bz, err := p.Marshal(original)
	require.NoError(t, err)

	result := &Test{}
	require.NoError(t, p.Unmarshal(bz, result))
	require.Equal(t, uint64(0), result.I)
}

func TestToAny(t *testing.T) {
	p := &Protobuf{}
	original := &Test{I: 99}

	anyMsg, err := p.ToAny(original)
	require.NoError(t, err)
	require.NotNil(t, anyMsg)
	require.NotEmpty(t, anyMsg.TypeUrl)
	require.NotEmpty(t, anyMsg.Value)
}

func TestFromAny(t *testing.T) {
	p := &Protobuf{}
	original := &Test{I: 77}

	anyMsg, err := p.ToAny(original)
	require.NoError(t, err)

	msg, err := p.FromAny(anyMsg)
	require.NoError(t, err)
	require.NotNil(t, msg)

	result, ok := msg.(*Test)
	require.True(t, ok)
	require.Equal(t, uint64(77), result.I)
}

func TestToAnyFromAnyRoundTrip(t *testing.T) {
	p := &Protobuf{}

	tests := []struct {
		name  string
		value uint64
	}{
		{"zero", 0},
		{"one", 1},
		{"large", 999999999},
		{"max_uint32", 4294967295},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := &Test{I: tt.value}
			anyMsg, err := p.ToAny(original)
			require.NoError(t, err)

			msg, err := p.FromAny(anyMsg)
			require.NoError(t, err)

			result, ok := msg.(*Test)
			require.True(t, ok)
			require.Equal(t, tt.value, result.I)
		})
	}
}

func TestFromAnyInvalidType(t *testing.T) {
	p := &Protobuf{}
	invalidAny := &anypb.Any{
		TypeUrl: "type.googleapis.com/nonexistent.Type",
		Value:   []byte{1, 2, 3},
	}
	_, err := p.FromAny(invalidAny)
	require.Error(t, err)
}

func TestFromAnyNilValue(t *testing.T) {
	p := &Protobuf{}
	original := &Test{I: 0}
	anyMsg, err := p.ToAny(original)
	require.NoError(t, err)

	// clear value
	anyMsg.Value = nil
	msg, err := p.FromAny(anyMsg)
	require.NoError(t, err)
	result, ok := msg.(*Test)
	require.True(t, ok)
	require.Equal(t, uint64(0), result.I)
}

func TestGetRawProtoFieldBytes(t *testing.T) {
	original := &Test{I: 42}
	bz, err := proto.Marshal(original)
	require.NoError(t, err)

	// field 1 is the "i" varint field
	fieldBytes, err := GetRawProtoField(bz, 1)
	require.NoError(t, err)
	require.NotEmpty(t, fieldBytes)
}

func TestGetRawProtoFieldNotFound(t *testing.T) {
	original := &Test{I: 42}
	bz, err := proto.Marshal(original)
	require.NoError(t, err)

	_, err = GetRawProtoField(bz, 99)
	require.Error(t, err)
	require.Contains(t, err.Error(), "not found")
}

func TestGetRawProtoFieldEmptyBytes(t *testing.T) {
	_, err := GetRawProtoField([]byte{}, 1)
	require.Error(t, err)
}

func TestGetRawProtoFieldInvalidTag(t *testing.T) {
	// truncated/corrupt tag
	_, err := GetRawProtoField([]byte{0x80}, 1)
	require.Error(t, err)
}

func TestGetRawProtoFieldBytesType(t *testing.T) {
	// create a proto message with a bytes field using anypb.Any
	// TypeUrl (field 1) is a string (bytes type), Value (field 2) is bytes
	anyMsg := &anypb.Any{
		TypeUrl: "type.googleapis.com/test.Test",
		Value:   []byte{0x08, 0x2A}, // varint 42
	}
	bz, err := proto.Marshal(anyMsg)
	require.NoError(t, err)

	// extract field 1 (TypeUrl - bytes type)
	fieldBytes, err := GetRawProtoField(bz, 1)
	require.NoError(t, err)
	require.Equal(t, "type.googleapis.com/test.Test", string(fieldBytes))

	// extract field 2 (Value - bytes type)
	fieldBytes, err = GetRawProtoField(bz, 2)
	require.NoError(t, err)
	require.Equal(t, []byte{0x08, 0x2A}, fieldBytes)
}

func TestNullifyProtoField(t *testing.T) {
	original := &Test{I: 42}
	bz, err := proto.Marshal(original)
	require.NoError(t, err)

	nullified, err := NullifyProtoField(bz, 1)
	require.NoError(t, err)

	result := &Test{}
	require.NoError(t, proto.Unmarshal(nullified, result))
	require.Equal(t, uint64(0), result.I)
}

func TestNullifyProtoFieldNotPresent(t *testing.T) {
	original := &Test{I: 42}
	bz, err := proto.Marshal(original)
	require.NoError(t, err)

	// nullify field 99 which doesn't exist - should return bytes as-is
	nullified, err := NullifyProtoField(bz, 99)
	require.NoError(t, err)

	result := &Test{}
	require.NoError(t, proto.Unmarshal(nullified, result))
	require.Equal(t, uint64(42), result.I)
}

func TestNullifyProtoFieldMultiField(t *testing.T) {
	anyMsg := &anypb.Any{
		TypeUrl: "type.googleapis.com/test.Test",
		Value:   []byte{0x08, 0x2A},
	}
	bz, err := proto.Marshal(anyMsg)
	require.NoError(t, err)

	// nullify field 1 (TypeUrl), keeping field 2 (Value)
	nullified, err := NullifyProtoField(bz, 1)
	require.NoError(t, err)

	result := &anypb.Any{}
	require.NoError(t, proto.Unmarshal(nullified, result))
	require.Empty(t, result.TypeUrl)
	require.Equal(t, []byte{0x08, 0x2A}, result.Value)
}

func TestNullifyProtoFieldEmptyBytes(t *testing.T) {
	nullified, err := NullifyProtoField([]byte{}, 1)
	require.NoError(t, err)
	require.Empty(t, nullified)
}

func TestNullifyProtoFieldInvalidTag(t *testing.T) {
	_, err := NullifyProtoField([]byte{0x80}, 1)
	require.Error(t, err)
}

func TestBinaryCodecInterface(t *testing.T) {
	var bc BinaryCodec = &Protobuf{}

	original := &Test{I: 123}
	bz, err := bc.Marshal(original)
	require.NoError(t, err)

	result := &Test{}
	require.NoError(t, bc.Unmarshal(bz, result))
	require.Equal(t, uint64(123), result.I)

	anyMsg, err := bc.ToAny(original)
	require.NoError(t, err)

	msg, err := bc.FromAny(anyMsg)
	require.NoError(t, err)
	require.Equal(t, uint64(123), msg.(*Test).I)
}
