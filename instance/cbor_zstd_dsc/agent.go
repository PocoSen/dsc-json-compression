package cbor_zstd_dsc

import (
	"dscModel/model"
	"errors"

	"github.com/goccy/go-json"
)

var errSubstitution = errors.New("error DictSubstitution Encode")

// Codec is CZ-DSC: DSC key substitution + CBOR serialisation + Zstd compression.
// Encoder/decoder are created once and reused across messages (unlike the
// original benchmark's zstand.Compress which rebuilt them per packet).
type Codec struct {
	m           *model.DSCModel
	sub         *dictSubstitution
	ser         *serialization
	compression *compressionMethod
	keyDict     map[string]int
}

// New builds a CZ-DSC codec. keyDict is the DSC key-substitution dictionary
// (trained on the training split only); zdict is the optional Zstd dictionary.
// Pass nil for zdict to run CZ-DSC without a Zstd dictionary.
func New(keyDict map[string]int, zdict []byte) (*Codec, error) {
	comp, err := newCompression(zdict)
	if err != nil {
		return nil, err
	}
	sub := &dictSubstitution{}
	ser := &serialization{}
	return &Codec{
		m:           model.NewDSCMethod(sub, ser, comp),
		sub:         sub,
		ser:         ser,
		compression: comp,
		keyDict:     keyDict,
	}, nil
}

func (c *Codec) Compress(jsonStr string) ([]byte, error) {
	return c.m.Compress(jsonStr, c.keyDict)
}

func (c *Codec) Decompress(compressed []byte) (string, error) {
	return c.m.Decompress(compressed, c.keyDict)
}

// SerializedBytes returns the exact byte sequence fed to Zstd for one message:
// DSC key substitution followed by canonical CBOR encoding.
// Use this on the training split to train a Zstd dictionary for CZ-DSC.
func (c *Codec) SerializedBytes(jsonStr string) ([]byte, error) {
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return nil, err
	}
	replaced := c.sub.Encode(data, c.keyDict)
	if replaced == nil {
		return nil, errSubstitution
	}
	return c.ser.Encode(replaced)
}

func (c *Codec) Close() {
	c.compression.Close()
}
