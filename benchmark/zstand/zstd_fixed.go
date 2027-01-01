package zstand

import "github.com/klauspost/compress/zstd"

// Codec wraps a reusable zstd encoder/decoder pair sharing one dictionary.
//
// The original benchmark created a new encoder and decoder for every packet
// (see zstd.go Compress/Decompress). That makes reported latency/throughput
// measure object construction rather than zstd itself. Create a Codec once and
// reuse it for every message; EncodeAll/DecodeAll are safe for concurrent use.
type Codec struct {
	enc *zstd.Encoder
	dec *zstd.Decoder
}

func NewCodec(dict []byte) (*Codec, error) {
	enc, err := zstd.NewWriter(nil, zstd.WithEncoderDict(dict))
	if err != nil {
		return nil, err
	}
	dec, err := zstd.NewReader(nil, zstd.WithDecoderDicts(dict))
	if err != nil {
		enc.Close()
		return nil, err
	}
	return &Codec{enc: enc, dec: dec}, nil
}

func (c *Codec) Compress(jsonStr string) ([]byte, error) {
	return c.enc.EncodeAll([]byte(jsonStr), nil), nil
}

func (c *Codec) Decompress(b []byte) ([]byte, error) {
	return c.dec.DecodeAll(b, nil)
}

func (c *Codec) Close() {
	c.enc.Close()
	c.dec.Close()
}
