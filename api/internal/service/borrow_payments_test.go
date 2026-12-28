package service

// Test tích hợp thu phí mượn qua VNPay (YC16, QĐ9). VNPay được giả lập bằng
// query ký đúng chuẩn như VNPay gửi về IPN/return.

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/HutechLibraryManagemant/library-management/api/internal/vnpay"
)

var testVNPay = &vnpay.Client{TmnCode: "TEST", HashSecret: "test-secret", PayURL: vnpay.SandboxURL, ReturnURL: "http://localhost/return"}

// vnpCallback tạo query VNPay gửi về cho phiếu thanh toán p (code "00" = thành công).
func vnpCallback(t *testing.T, p *BorrowPayment, amount int, code string) url.Values {
	t.Helper()
	u, err := url.Parse(p.PayURL)
	must(t, err)
	q := url.Values{
		"vnp_TmnCode": {testVNPay.TmnCode}, "vnp_TxnRef": {u.Query().Get("vnp_TxnRef")},
		"vnp_Amount": {strconv.Itoa(amount * 100)}, "vnp_ResponseCode": {code}, "vnp_TransactionStatus": {code},
		"vnp_BankCode": {"NCB"}, "vnp_TransactionNo": {"14000001"}, "vnp_OrderInfo": {u.Query().Get("vnp_OrderInfo")},
		"vnp_PayDate": {"20261114101500"},
	}
	m := hmac.New(sha512.New, []byte(testVNPay.HashSecret))
	m.Write([]byte(q.Encode()))
	q.Set("vnp_SecureHash", hex.EncodeToString(m.Sum(nil)))
	return q
}

func (f *fixture) confirm(t *testing.T, q url.Values) PaymentOutcome {
	t.Helper()
	out, err := f.loans.ConfirmVNPay(f.ctx, q)
	must(t, err)
	return out
}

func TestBorrowFeePaid(t *testing.T) {
	f := setup(t)
	must(t, f.settings.Update(f.ctx, map[string]int{"borrow_fee": 5000, "max_loans": 2}))
	a, b := f.reader(t, "A"), f.reader(t, "B")
	_, bc := f.book(t, "Go", 100000, 3)

	res, err := f.borrow(a, bc[0], bc[1])
	must(t, err)
	p := res.Payment
	if res.LoanID != 0 || p == nil || p.Status != "pending" || p.Amount != 10000 || len(res.Items) != 2 {
		t.Fatalf("phải tạo phiếu thanh toán 10.000 đ, chưa lập phiếu mượn: %+v %+v", res, p)
	}
	if f.copyStatus(t, bc[0]) != "borrowed" {
		t.Fatalf("cuốn chờ thanh toán phải được giữ, đang %s", f.copyStatus(t, bc[0]))
	}
	_, err = f.borrow(b, bc[0])
	wantCode(t, err, "COPY_NOT_AVAILABLE")
	_, err = f.borrow(a, bc[2])
	wantCode(t, err, "LOAN_LIMIT_EXCEEDED") // 2 cuốn chờ thanh toán đã tính vào QĐ3

	bad := vnpCallback(t, p, 10000, "00")
	bad.Set("vnp_Amount", "100")
	if out := f.confirm(t, bad); out.Code != "97" {
		t.Fatalf("sửa số tiền sau khi ký: mã %s, muốn 97", out.Code)
	}
	if out := f.confirm(t, vnpCallback(t, p, 5000, "00")); out.Code != "04" {
		t.Fatalf("trả thiếu tiền: mã %s, muốn 04", out.Code)
	}

	clock = clock.Add(3 * time.Minute)
	if out := f.confirm(t, vnpCallback(t, p, 10000, "00")); out.Code != "00" || out.Status != "paid" {
		t.Fatalf("thanh toán thành công: %+v", out)
	}
	if out := f.confirm(t, vnpCallback(t, p, 10000, "00")); out.Code != "02" || out.Status != "paid" {
		t.Fatalf("VNPay gửi lại lần 2 phải báo đã xử lý: %+v", out)
	}
	got, err := f.loans.GetBorrowPayment(f.ctx, p.ID)
	must(t, err)
	if got.Status != "paid" || got.Loan == nil || len(got.Loan.Items) != 2 || got.Loan.Items[0].DueDate.VN() != "28/11/2026" {
		t.Fatalf("đã trả phải có phiếu mượn 2 cuốn hạn 28/11/2026: %+v %+v", got, got.Loan)
	}
	elig, err := f.loans.CheckCard(f.ctx, *a.CardNo)
	must(t, err)
	if elig.Reader.ActiveLoans != 2 || elig.BorrowFee != 5000 {
		t.Fatalf("A phải đang mượn 2 cuốn: %+v", elig.Reader)
	}
}

func TestBorrowFeeFailedCancelledExpired(t *testing.T) {
	f := setup(t)
	a, b := f.reader(t, "A"), f.reader(t, "B")
	bookID, bc := f.book(t, "Go", 100000, 1)
	_, other := f.book(t, "Vue", 100000, 1)

	// Cuốn Go đang giữ cho B (YC14)
	_, err := f.borrow(a, bc[0])
	must(t, err)
	_, err = f.me.Reserve(f.ctx, b.UserID, bookID)
	must(t, err)
	_, err = f.giveBack(bc[0], "normal", 0)
	must(t, err)
	must(t, f.settings.Update(f.ctx, map[string]int{"borrow_fee": 5000}))

	heldForB := func(when string) {
		t.Helper()
		c, err := f.loans.LookupCopy(f.ctx, bc[0])
		must(t, err)
		if c.Status != "reserved" || c.HeldForID == nil || *c.HeldForID != b.ID {
			t.Fatalf("%s: cuốn phải giữ lại cho B, đang %s", when, c.Status)
		}
	}

	// Thanh toán thất bại (khách hủy trên VNPay, mã 24)
	res, err := f.borrow(b, bc[0], other[0])
	must(t, err)
	if out := f.confirm(t, vnpCallback(t, res.Payment, 10000, "24")); out.Code != "00" || out.Status != "failed" {
		t.Fatalf("thanh toán thất bại: %+v", out)
	}
	heldForB("sau khi thất bại")
	if f.copyStatus(t, other[0]) != "available" {
		t.Fatalf("cuốn không đặt giữ phải về kệ, đang %s", f.copyStatus(t, other[0]))
	}

	// Thủ thư hủy
	res, err = f.borrow(b, bc[0])
	must(t, err)
	must(t, f.loans.CancelBorrowPayment(f.ctx, res.Payment.ID))
	heldForB("sau khi hủy")
	wantCode(t, f.loans.CancelBorrowPayment(f.ctx, res.Payment.ID), "PAYMENT_NOT_PENDING")
	if out := f.confirm(t, vnpCallback(t, res.Payment, 5000, "00")); out.Code != "02" {
		t.Fatalf("phiếu đã hủy thì không lập phiếu mượn: %+v", out)
	}

	// Quá hạn: sau 15 phút + 5 phút chờ thì trả cuốn về
	res, err = f.borrow(b, bc[0])
	must(t, err)
	clock = clock.Add(16 * time.Minute)
	got, err := f.loans.GetBorrowPayment(f.ctx, res.Payment.ID)
	must(t, err)
	if got.Status != "pending" {
		t.Fatalf("còn trong thời gian chờ VNPay thì chưa hết hạn, đang %s", got.Status)
	}
	clock = clock.Add(5 * time.Minute)
	got, err = f.loans.GetBorrowPayment(f.ctx, res.Payment.ID)
	must(t, err)
	if got.Status != "expired" {
		t.Fatalf("quá hạn phải chuyển expired, đang %s", got.Status)
	}
	heldForB("sau khi quá hạn")
}

func TestBorrowFeeNeedsVNPay(t *testing.T) {
	f := setup(t)
	f.loans.VNPay = nil
	must(t, f.settings.Update(f.ctx, map[string]int{"borrow_fee": 5000}))
	r := f.reader(t, "A")
	_, bc := f.book(t, "Go", 100000, 1)
	elig, err := f.loans.CheckCard(f.ctx, *r.CardNo)
	must(t, err)
	if len(elig.Problems) != 1 {
		t.Fatalf("phải báo chưa cấu hình VNPay: %v", elig.Problems)
	}
	_, err = f.borrow(r, bc[0])
	wantCode(t, err, "PAYMENT_NOT_CONFIGURED")

	must(t, f.settings.Update(f.ctx, map[string]int{"borrow_fee": 0}))
	res, err := f.borrow(r, bc[0])
	must(t, err)
	if res.LoanID == 0 || res.Payment != nil {
		t.Fatalf("phí 0 thì lập phiếu mượn ngay: %+v", res)
	}
}

func TestTC32MockGateway(t *testing.T) {
	f := setup(t)
	f.loans.VNPay = vnpay.NewMock("http://localhost:8080")
	must(t, f.settings.Update(f.ctx, map[string]int{"borrow_fee": 5000}))
	r := f.reader(t, "A")
	_, bc := f.book(t, "Go", 100000, 1)
	pay := func(success bool) (*BorrowPayment, PaymentOutcome) {
		t.Helper()
		res, err := f.borrow(r, bc[0])
		must(t, err)
		if !res.Payment.Mock {
			t.Fatal("phiếu thanh toán phải ghi là giả lập")
		}
		u, err := url.Parse(res.Payment.PayURL)
		must(t, err)
		q, ok := f.loans.VNPay.MockResult(u.Query(), success)
		if !ok {
			t.Fatal("đơn vừa tạo phải hợp lệ")
		}
		return res.Payment, f.confirm(t, q)
	}

	if _, out := pay(false); out.Status != "failed" || f.copyStatus(t, bc[0]) != "available" {
		t.Fatalf("hủy giao dịch thì cuốn phải về kệ: %+v", out)
	}
	p, out := pay(true)
	got, err := f.loans.GetBorrowPayment(f.ctx, p.ID)
	must(t, err)
	if out.Status != "paid" || !got.Mock || got.Loan == nil || len(got.Loan.Items) != 1 {
		t.Fatalf("trả xong phải có phiếu mượn: %+v %+v", out, got)
	}
}
