package msgpack_lz4_dsc

import (
	"DSC_Middleware_Core/dsc/framework/model/compresses/lz4"
)

type compressionMethod struct{}

func (c *compressionMethod) Compress(data []byte) ([]byte, error) {
	return lz4.Compress(data)
}

func (c *compressionMethod) Decompress(data []byte) ([]byte, error) {
	return lz4.Decompress(data)
}
