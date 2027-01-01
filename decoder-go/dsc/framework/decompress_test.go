package DscFrameWork

import (
	"DSC_Middleware_Core/dsc/framework/instance/cbor_fastlz_dsc"
	"encoding/hex"
	"fmt"
	"testing"
)

func TestFrameWork(t *testing.T) {
	dict := map[string]int{}
	sampleJson := `{"type":3,"v1":"A0=0B0=0C0=0","v2":"A1=220B1=220C0=0","v6":"A0=0B0=0C1=220"}`

	compressedData, _ := cbor_fastlz_dsc.Compress(sampleJson, dict)
	decompressData, _ := cbor_fastlz_dsc.Decompress(compressedData, dict)

	fmt.Printf("compressed %0X\n", compressedData)
	fmt.Println(decompressData)

	hexString := "0BA44276325041313D3232304260050843303D304276314C4140072003800F01364EE0000F0A313D323230447479706503"
	data, _ := hex.DecodeString(hexString)
	decompressData2, _ := cbor_fastlz_dsc.Decompress(data, dict)
	fmt.Printf("compressed2 %0X\n", data)
	fmt.Println(decompressData2)
}
