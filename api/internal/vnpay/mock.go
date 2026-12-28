package vnpay

import (
	"crypto/rand"
	"net/url"
)

// NewMock tạo cổng VNPay giả lập để demo (VNPAY_MOCK=true): mã QR mở trang trả tiền giả lập
// của chính hệ thống, không trừ tiền thật. Chữ ký vẫn tạo và kiểm như cổng thật; chuỗi bí mật
// sinh mới mỗi lần chạy nên phiếu đang chờ lúc khởi động lại server phải lập lại.
func NewMock(publicURL string) *Client {
	return &Client{
		TmnCode: "DEMO", HashSecret: rand.Text(), Mock: true,
		PayURL:    publicURL + "/thanh-toan/vnpay-gia-lap",
		ReturnURL: publicURL + "/api/v1/payments/vnpay/return",
	}
}

// MockResult ký kết quả cho đơn trong query của PaymentURL, giống query VNPay gửi về.
// Trả false khi không chạy cổng giả lập hoặc đơn sai chữ ký.
func (c *Client) MockResult(order url.Values, success bool) (url.Values, bool) {
	if c == nil || !c.Mock || !c.Verify(order) {
		return nil, false
	}
	code := "24" // khách hủy giao dịch
	if success {
		code = "00"
	}
	q := url.Values{
		"vnp_TmnCode": {c.TmnCode}, "vnp_TxnRef": {order.Get("vnp_TxnRef")}, "vnp_Amount": {order.Get("vnp_Amount")},
		"vnp_ResponseCode": {code}, "vnp_TransactionStatus": {code},
		"vnp_BankCode": {"DEMO"}, "vnp_TransactionNo": {order.Get("vnp_TxnRef")},
	}
	q.Set("vnp_SecureHash", c.sign(q.Encode()))
	return q, true
}
