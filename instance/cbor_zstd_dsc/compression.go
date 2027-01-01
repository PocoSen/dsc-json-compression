package cbor_zstd_dsc

import (
	"github.com/klauspost/compress/zstd"
)

type compressionMethod struct {
	enc *zstd.Encoder
	dec *zstd.Decoder
}

func newCompression(zdict []byte) (*compressionMethod, error) {
	var enc *zstd.Encoder
	var dec *zstd.Decoder
	var err error
	if len(zdict) > 0 {
		enc, err = zstd.NewWriter(nil, zstd.WithEncoderDict(zdict))
		if err != nil {
			return nil, err
		}
		dec, err = zstd.NewReader(nil, zstd.WithDecoderDicts(zdict))
		if err != nil {
			enc.Close()
			return nil, err
		}
	} else {
		enc, err = zstd.NewWriter(nil)
		if err != nil {
			return nil, err
		}
		dec, err = zstd.NewReader(nil)
		if err != nil {
			enc.Close()
			return nil, err
		}
	}
	return &compressionMethod{enc: enc, dec: dec}, nil
}

func (c *compressionMethod) Compress(data []byte) ([]byte, error) {
	return c.enc.EncodeAll(data, nil), nil
}

func (c *compressionMethod) Decompress(data []byte) ([]byte, error) {
	return c.dec.DecodeAll(data, nil)
}

func (c *compressionMethod) Close() {
	c.enc.Close()
	c.dec.Close()
}
