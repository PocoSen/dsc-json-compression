package msgpack_lz4hc_dsc

import (
	"DSC_Middleware_Core/dsc/framework/model/compresses/lz4"
)

type compressionMethod struct{}

func (c *compressionMethod) Compress(data []byte) ([]byte, error) {
	return lz4.CompressHC(data)
}

func (c *compressionMethod) Decompress(data []byte) ([]byte, error) {
	return lz4.DecompressHC(data)
}
