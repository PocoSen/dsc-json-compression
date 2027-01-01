package msgpack_snappy_dsc

import (
	"dscModel/model/compresses/snappy"
)

type compressionMethod struct{}

func (c *compressionMethod) Compress(data []byte) ([]byte, error) {
	return snappy.Compress(data)
}

func (c *compressionMethod) Decompress(data []byte) ([]byte, error) {
	return snappy.Decompress(data)
}
