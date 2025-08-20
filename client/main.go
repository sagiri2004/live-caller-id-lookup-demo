// ---------------------------
// Client (client.go)
// ---------------------------

// Client tối giản tạo selection vector, mã hoá và gửi lên server.
// Client giữ secret key (SK) để giải mã ciphertext kết quả do server trả về.

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/tuneinsight/lattigo/v4/ckks"
	"github.com/tuneinsight/lattigo/v4/rlwe"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func computeLogSlots(n int) int {
	l := 0
	for (1<<l) < n {
		l++
	}
	return l
}

func main() {
	params, err := ckks.NewParametersFromLiteral(ckks.PN12QP109)
	must(err)

	kgen := ckks.NewKeyGenerator(params)
	sk, pk := kgen.GenKeyPair()
	// Với ví dụ ct-pt đơn giản này, client không cần gửi khoá nào cho server.

	encoder := ckks.NewEncoder(params)
	encryptor := ckks.NewEncryptor(params, pk)
	decryptor := ckks.NewDecryptor(params, sk)

	// Chọn chỉ số cần truy vấn (ví dụ 1 -> phần tử thứ 2)
	targetIndex := 3
	// Phải khớp với độ dài DB phía server dùng khi chuẩn bị Plaintext DB
	dbLen := 4
	// Áp dụng chính sách logSlots giống server: tối thiểu đủ chứa dữ liệu, cộng thêm 1 nếu có thể
	minLogSlots := computeLogSlots(dbLen)
	maxLogSlots := params.LogSlots()
	if minLogSlots < maxLogSlots {
		minLogSlots++
	}
	logSlots := minLogSlots
	size := 1 << logSlots

	// Tạo selection vector độ dài đúng bằng số slot
	selection := make([]complex128, size)
	for i := range selection {
		selection[i] = complex(0, 0)
	}
	selection[targetIndex] = complex(1.0, 0)

	// Encode selection thành Plaintext tại level tối đa, scale mặc định
	ptSel := encoder.EncodeNew(selection, params.MaxLevel(), params.DefaultScale(), logSlots)
	ctSel := encryptor.EncryptNew(ptSel)

	// Gửi truy vấn lên server
	qBody := struct {
		EncQuery []byte `json:"enc_query"`
	}{EncQuery: func() []byte { b, _ := ctSel.MarshalBinary(); return b }()}
	qJSON, _ := json.Marshal(qBody)

	fmt.Println("DEBUG: sending query to server")
	fmt.Println("DEBUG: query: ", qJSON)	
	resp, err := http.Post("http://localhost:8080/query", "application/json", bytes.NewBuffer(qJSON))
	must(err)
	respBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var qr struct { EncResult []byte `json:"enc_result"` }
	must(json.Unmarshal(respBody, &qr))

	ctRes := new(rlwe.Ciphertext)
	must(ctRes.UnmarshalBinary(qr.EncResult))

	ptRes := decryptor.DecryptNew(ctRes)
	vals := encoder.Decode(ptRes, logSlots)
	fmt.Printf("Selected index %d -> approx value: %.6f\n", targetIndex, real(vals[targetIndex]))
	// In thông tin chẩn đoán: các slot có trị tuyệt đối đáng kể
	threshold := 1e-3
	for i := 0; i < len(vals); i++ {
		v := real(vals[i])
		if v > threshold || v < -threshold {
			fmt.Printf("slot[%d] = %.6f\n", i, v)
		}
	}
}
