package msgpack_miniz_dsc

import (
	"dscModel/model/compresses/miniz"
)

type compressionMethod struct{}

func (c *compressionMethod) Compress(data []byte) ([]byte, error) {
	return miniz.Compress(data)
}

func (c *compressionMethod) Decompress(data []byte) ([]byte, error) {
	return miniz.Decompress(data)
}
