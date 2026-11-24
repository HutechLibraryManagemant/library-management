package vnpay

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestPaymentURLSignsAndVerifies(t *testing.T) {
	c := &Client{TmnCode: "TEST1234", HashSecret: "SECRET", PayURL: SandboxURL, ReturnURL: "http://localhost:5173/api/v1/payments/vnpay/return"}
	created := time.Date(2026, 11, 18, 14, 0, 0, 0, time.UTC)
	link := c.PaymentURL(Order{
		TxnRef: "ABC123", Amount: 10000, Info: "Phi muon sach ABC123", IPAddr: "127.0.0.1",
		CreatedAt: created, ExpiresAt: created.Add(15 * time.Minute),
	})
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if got := q.Get("vnp_Amount"); got != "1000000" {
		t.Errorf("vnp_Amount = %s, muốn 1000000 (đồng × 100)", got)
	}
	if got := q.Get("vnp_CreateDate"); got != "20261118210000" {
		t.Errorf("vnp_CreateDate = %s, muốn giờ Việt Nam 20261118210000", got)
	}
	if !strings.Contains(u.RawQuery, "vnp_OrderInfo=Phi+muon+sach+ABC123") {
		t.Errorf("khoảng trắng phải mã hóa thành '+': %s", u.RawQuery)
	}
	if !c.Verify(q) {
		t.Fatal("chữ ký của URL vừa tạo không hợp lệ")
	}

	q.Set("vnp_Amount", "100")
	if c.Verify(q) {
		t.Fatal("đổi số tiền mà chữ ký vẫn hợp lệ")
	}
	if (&Client{HashSecret: "KHAC"}).Verify(u.Query()) {
		t.Fatal("ký bằng secret khác mà vẫn hợp lệ")
	}
}

func TestParseResult(t *testing.T) {
	q := url.Values{
		"vnp_TxnRef": {"ABC123"}, "vnp_Amount": {"1000000"}, "vnp_ResponseCode": {"00"},
		"vnp_TransactionStatus": {"00"}, "vnp_BankCode": {"NCB"}, "vnp_TransactionNo": {"14123456"},
	}
	r := ParseResult(q)
	if !r.Success || r.Amount != 10000 || r.TxnRef != "ABC123" || r.BankCode != "NCB" {
		t.Fatalf("kết quả sai: %+v", r)
	}
	q.Set("vnp_ResponseCode", "24") // khách hủy giao dịch
	if ParseResult(q).Success {
		t.Fatal("mã 24 không phải thành công")
	}
}
