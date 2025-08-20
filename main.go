// pir_ckks_server_client.go
// Ví dụ tối giản triển khai PIR với CKKS bằng phép nhân ct-pt (ciphertext * plaintext).
// Luồng xử lý:
// - Server giữ DB ở dạng plaintext (mã hoá theo kiểu Slots thành 1 Plaintext duy nhất)
// - Client tạo selection vector (1 ở chỉ số cần truy vấn, 0 ở chỗ khác), mã hoá -> ciphertext và gửi lên server
// - Server tính tích theo từng slot: Enc(selection) * Plain(DB), trả ciphertext kết quả cho client
// - Client giải mã ciphertext kết quả và đọc giá trị tại slot mong muốn
// Lưu ý: CKKS là mã hoá xấp xỉ nên kết quả có sai số nhỏ; cần chọn logSlots/scale phù hợp cho ứng dụng thực tế.

package main

// ---------------------------
// Server (main.go)
// ---------------------------

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/tuneinsight/lattigo/v4/ckks"
	"github.com/tuneinsight/lattigo/v4/rlwe"
)

// Các biến/đối tượng toàn cục phục vụ xử lý PIR
var (
	params  ckks.Parameters  // Tham số CKKS dùng chung
	encoder ckks.Encoder     // Bộ encode/decode giữa []complex128 và Plaintext theo Slots
	evaluator ckks.Evaluator // Bộ thực thi phép tính HE (nhân/cộng/…)
	mtx sync.Mutex           // Khoá để tránh race khi xử lý đồng thời

	// DB được encode vào một Plaintext (vector các slot)
	ptDB *rlwe.Plaintext

	// logSlots: số mũ sao cho số slot = 2^logSlots, phải nhất quán giữa server và client
	logSlots int
)

type queryReq struct {
	EncQuery []byte `json:"enc_query"` // Ciphertext của selection vector từ client
}

type queryResp struct {
	EncResult []byte `json:"enc_result"` // Ciphertext kết quả (vector có giá trị ở slot được chọn)
}

func initHE() {
	var err error
	params, err = ckks.NewParametersFromLiteral(ckks.PN12QP109)
	if err != nil {
		panic(err)
	}
	encoder = ckks.NewEncoder(params)
	// Với phép nhân ct-pt cơ bản không cần Relinearization/Galois keys
	evaluator = ckks.NewEvaluator(params, rlwe.EvaluationKey{})
}


// Tính logSlots nhỏ nhất sao cho 2^logSlots >= n
func computeMinLogSlots(n int) int {
	l := 0
	for (1<<l) < n {
		l++
	}
	return l
}

func prepareDB(values []float64) error {
	// 1) Tính logSlots tối thiểu đủ chứa toàn bộ phần tử DB
	minLogSlots := computeMinLogSlots(len(values))

	// 2) Kiểm tra với giới hạn tham số CKKS
	maxLogSlots := params.LogSlots() // logSlots tối đa mà params hỗ trợ
	if minLogSlots > maxLogSlots {
		return fmt.Errorf("DB quá lớn: cần %d slots (log=%d) nhưng params chỉ hỗ trợ logSlots=%d (max slots=%d)",
			1<<minLogSlots, minLogSlots, maxLogSlots, 1<<maxLogSlots)
	}

	// 3) Chọn logSlots dùng chung cho encode/decode
	//    Một số chế độ có thể làm số slot hiệu dụng giảm; ví dụ này tăng thêm 1 nếu còn dư địa
	chosenLogSlots := minLogSlots
	if chosenLogSlots < maxLogSlots {
		chosenLogSlots++
	}
	logSlots = chosenLogSlots
	size := 1 << logSlots

	// 4) Xây dựng vector giá trị độ dài đúng = số slot (đệm 0 ở phần dư)
	vals := make([]complex128, size)
	for i := 0; i < len(values); i++ {
		vals[i] = complex(values[i], 0)
	}

	// 5) In ra thông tin debug hữu ích
	fmt.Printf("DEBUG: prepareDB: len(values)=%d, chosen logSlots=%d, slots=%d, params.LogSlots=%d\n",
		len(values), logSlots, size, maxLogSlots)

	// 6) Encode Plaintext DB tại level tối đa và scale = 1.0 để tránh tràn/không khớp level khi nhân ct-pt
	ptDB = encoder.EncodeNew(vals, params.MaxLevel(), rlwe.NewScale(1.0), logSlots)
	return nil
}

func handleQuery(c *gin.Context) {
	var body queryReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query payload: " + err.Error()})
		return
	}

	mtx.Lock()
	defer mtx.Unlock()

	if ptDB == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server db not prepared"}) // DB chưa được chuẩn bị
		return
	}

	//log check selection vector
	fmt.Println("DEBUG: selection vector: ", body.EncQuery)

	q := new(rlwe.Ciphertext)
	if err := q.UnmarshalBinary(body.EncQuery); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad enc_query: " + err.Error()})
		return
	}

	// Nhân ct-pt (Enc(selection) * Plain(DB)) theo từng slot:
	// - slot i = selection[i] * db[i]
	// - nếu selection có 1 tại chỉ số k và 0 nơi khác, kết quả sẽ mang db[k] ở slot k

	//log check selection vector
	fmt.Println("DEBUG: selection vector: ", q)

	prod := evaluator.MulRelinNew(q, ptDB)

	bs, err := prod.MarshalBinary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "marshal result failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, queryResp{EncResult: bs})
}

func main() {
	initHE()

	// DB minh hoạ gồm 4 giá trị
	values := []float64{123456789, 987654321, 555666777, 111222333}
	if err := prepareDB(values); err != nil {
		panic(err)
	}

	r := gin.Default()
	r.POST("/query", handleQuery) // Endpoint phục vụ truy vấn PIR

	fmt.Println("🚀 PIR backend running on :8080")
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}

