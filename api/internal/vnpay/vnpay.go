// Package vnpay tạo URL thanh toán và kiểm chữ ký kết quả của cổng VNPay (API 2.1.0).
//
// Chữ ký = HMAC-SHA512(secret, chuỗi query): các tham số vnp_* sắp theo tên,
// khóa và giá trị mã hóa như urlencode của PHP (khoảng trắng thành '+'),
// nối bằng '&'. url.Values.Encode cho đúng chuỗi này.
package vnpay

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// SandboxURL là trang thanh toán của môi trường test.
const SandboxURL = "https://sandbox.vnpayment.vn/paymentv2/vpcpay.html"

// VNPay đọc và ghi thời gian theo giờ Việt Nam.
var vnTime = time.FixedZone("GMT+7", 7*60*60)

type Client struct {
	TmnCode    string // mã website (vnp_TmnCode)
	HashSecret string // chuỗi bí mật để ký
	PayURL     string // trang thanh toán của VNPay
	ReturnURL  string // VNPay chuyển trình duyệt của người trả về đây
	Mock       bool   // cổng giả lập để demo (NewMock)
}

type Order struct {
	TxnRef    string // mã giao dịch phía mình, không trùng
	Amount    int    // đồng
	Info      string // nội dung, không dấu
	IPAddr    string
	CreatedAt time.Time
	ExpiresAt time.Time // sau thời điểm này VNPay không nhận thanh toán
}

// PaymentURL trả link mở trang thanh toán của VNPay cho đơn o.
func (c *Client) PaymentURL(o Order) string {
	q := url.Values{}
	q.Set("vnp_Version", "2.1.0")
	q.Set("vnp_Command", "pay")
	q.Set("vnp_TmnCode", c.TmnCode)
	q.Set("vnp_Amount", strconv.Itoa(o.Amount*100)) // VNPay tính theo đơn vị 1/100 đồng
	q.Set("vnp_CurrCode", "VND")
	q.Set("vnp_TxnRef", o.TxnRef)
	q.Set("vnp_OrderInfo", o.Info)
	q.Set("vnp_OrderType", "other")
	q.Set("vnp_Locale", "vn")
	q.Set("vnp_ReturnUrl", c.ReturnURL)
	q.Set("vnp_IpAddr", o.IPAddr)
	q.Set("vnp_CreateDate", o.CreatedAt.In(vnTime).Format("20060102150405"))
	q.Set("vnp_ExpireDate", o.ExpiresAt.In(vnTime).Format("20060102150405"))
	if c.Mock { // trang giả lập chỉ cần hai tham số này; link ngắn thì mã QR thưa, dễ quét khi trình chiếu
		q = url.Values{"vnp_Amount": q["vnp_Amount"], "vnp_TxnRef": q["vnp_TxnRef"]}
	}
	data := q.Encode()
	return c.PayURL + "?" + data + "&vnp_SecureHash=" + c.sign(data)
}

// Verify kiểm chữ ký của query VNPay gửi về (IPN hoặc trang return).
func (c *Client) Verify(q url.Values) bool {
	data := url.Values{}
	for k, v := range q {
		if strings.HasPrefix(k, "vnp_") && k != "vnp_SecureHash" && k != "vnp_SecureHashType" {
			data[k] = v
		}
	}
	got := strings.ToLower(q.Get("vnp_SecureHash"))
	return hmac.Equal([]byte(got), []byte(c.sign(data.Encode())))
}

// Result là phần kết quả trong query VNPay gửi về.
type Result struct {
	TxnRef        string
	Amount        int // đồng
	Success       bool
	BankCode      string
	TransactionNo string
}

// ParseResult đọc kết quả giao dịch; chỉ dùng sau khi Verify trả true.
func ParseResult(q url.Values) Result {
	amount, _ := strconv.Atoi(q.Get("vnp_Amount"))
	return Result{
		TxnRef:        q.Get("vnp_TxnRef"),
		Amount:        amount / 100,
		Success:       q.Get("vnp_ResponseCode") == "00" && q.Get("vnp_TransactionStatus") == "00",
		BankCode:      q.Get("vnp_BankCode"),
		TransactionNo: q.Get("vnp_TransactionNo"),
	}
}

func (c *Client) sign(data string) string {
	m := hmac.New(sha512.New, []byte(c.HashSecret))
	m.Write([]byte(data))
	return hex.EncodeToString(m.Sum(nil))
}
