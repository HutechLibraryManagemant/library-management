package handler

import (
	"log"
	"net/http"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/service"
)

// ---------- Độc giả, thẻ (YC02, YC03) ----------

func (h *Handler) ListReaders(c *gin.Context) {
	res, err := h.Readers.List(c.Request.Context(), c.Query("q"), page(c))
	reply(c, res, err)
}

func (h *Handler) GetReader(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.Readers.Get(c.Request.Context(), id)
	reply(c, res, err)
}

func (h *Handler) CreateReader(c *gin.Context) {
	var in service.ReaderInput
	if !bind(c, &in) {
		return
	}
	res, err := h.Readers.Create(c.Request.Context(), in, userID(c))
	reply(c, res, err, http.StatusCreated)
}

func (h *Handler) RenewCard(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.Readers.RenewCard(c.Request.Context(), id)
	reply(c, res, err)
}

type cardStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=active locked"`
}

func (h *Handler) SetCardStatus(c *gin.Context) {
	id, ok := idParam(c, "id")
	var req cardStatusRequest
	if !ok || !bind(c, &req) {
		return
	}
	res, err := h.Readers.SetCardStatus(c.Request.Context(), id, req.Status)
	reply(c, res, err)
}

// ---------- Mượn, trả (YC06, YC07) ----------

// CheckCard: GET /admin/loans/check?card_no= — độc giả và lý do không được mượn.
func (h *Handler) CheckCard(c *gin.Context) {
	res, err := h.Loans.CheckCard(c.Request.Context(), c.Query("card_no"))
	reply(c, res, err)
}

// LookupCopy: GET /admin/loans/copy?barcode= — thông tin cuốn sách trước khi thêm vào giỏ.
func (h *Handler) LookupCopy(c *gin.Context) {
	res, err := h.Loans.LookupCopy(c.Request.Context(), c.Query("barcode"))
	reply(c, res, err)
}

func (h *Handler) Borrow(c *gin.Context) {
	var in service.BorrowInput
	if !bind(c, &in) {
		return
	}
	in.ClientIP = c.ClientIP()
	res, err := h.Loans.Borrow(c.Request.Context(), in, userID(c))
	reply(c, res, err, http.StatusCreated)
}

// ---------- Thu phí mượn qua VNPay (YC16) ----------

// GetBorrowPayment: GET /admin/borrow-payments/:id — quầy hỏi định kỳ xem độc giả đã trả chưa.
func (h *Handler) GetBorrowPayment(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.Loans.GetBorrowPayment(c.Request.Context(), id)
	reply(c, res, err)
}

func (h *Handler) CancelBorrowPayment(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	reply(c, nil, h.Loans.CancelBorrowPayment(c.Request.Context(), id), http.StatusNoContent)
}

// VNPayIPN: VNPay gọi từ server của họ để báo kết quả; trả lời theo định dạng VNPay quy định.
func (h *Handler) VNPayIPN(c *gin.Context) {
	out, err := h.Loans.ConfirmVNPay(c.Request.Context(), c.Request.URL.Query())
	if err != nil {
		log.Printf("VNPay IPN: %v", err)
	}
	c.JSON(http.StatusOK, gin.H{"RspCode": out.Code, "Message": out.Message})
}

// VNPayReturn: VNPay chuyển trình duyệt của người trả về đây. Xử lý như IPN (phòng khi IPN
// không tới được, vd. chạy ở máy cá nhân) rồi chuyển sang trang kết quả của giao diện.
func (h *Handler) VNPayReturn(c *gin.Context) {
	out, err := h.Loans.ConfirmVNPay(c.Request.Context(), c.Request.URL.Query())
	if err != nil {
		log.Printf("VNPay return: %v", err)
	}
	q := url.Values{"status": {out.Status}}
	if out.Status == "" {
		q.Set("status", "invalid")
	} else {
		q.Set("amount", strconv.Itoa(out.Amount))
	}
	c.Redirect(http.StatusFound, "/thanh-toan/ket-qua?"+q.Encode())
}

// VNPayMock: nút Thanh toán / Hủy trên trang VNPay giả lập (VNPAY_MOCK) gửi về đây. Ký kết quả
// rồi chuyển sang trang return, nên phần xử lý phía sau giống hệt cổng thật.
func (h *Handler) VNPayMock(c *gin.Context) {
	q, ok := h.Loans.VNPay.MockResult(c.Request.URL.Query(), c.Query("success") == "1")
	if !ok {
		c.Redirect(http.StatusFound, "/thanh-toan/ket-qua?status=invalid")
		return
	}
	c.Redirect(http.StatusFound, "/api/v1/payments/vnpay/return?"+q.Encode())
}

// ReturnLookup: GET /admin/returns/lookup?barcode= — lượt mượn đang mở và phạt trễ dự tính.
func (h *Handler) ReturnLookup(c *gin.Context) {
	res, err := h.Loans.ReturnLookup(c.Request.Context(), c.Query("barcode"))
	reply(c, res, err)
}

func (h *Handler) Return(c *gin.Context) {
	var in service.ReturnInput
	if !bind(c, &in) {
		return
	}
	res, err := h.Loans.Return(c.Request.Context(), in, userID(c))
	reply(c, res, err)
}

// ---------- Thu phạt (YC08) ----------

// DebtByCard: GET /admin/payments/debt?card_no=
func (h *Handler) DebtByCard(c *gin.Context) {
	res, err := h.Fines.DebtByCard(c.Request.Context(), c.Query("card_no"))
	reply(c, res, err)
}

func (h *Handler) ListPayments(c *gin.Context) {
	res, err := h.Fines.ListPayments(c.Request.Context(), page(c))
	reply(c, res, err)
}

func (h *Handler) CollectPayment(c *gin.Context) {
	var in service.PaymentInput
	if !bind(c, &in) {
		return
	}
	res, err := h.Fines.Collect(c.Request.Context(), in, userID(c))
	reply(c, res, err, http.StatusCreated)
}

// ---------- Độc giả tự phục vụ (YC09, YC12, YC14) ----------

func (h *Handler) MyCard(c *gin.Context) {
	res, err := h.Me.Card(c.Request.Context(), userID(c))
	reply(c, res, err)
}

// MyLoans: GET /me/loans?status=active|history
func (h *Handler) MyLoans(c *gin.Context) {
	res, err := h.Me.Loans(c.Request.Context(), userID(c), c.DefaultQuery("status", "active"))
	reply(c, res, err)
}

func (h *Handler) RenewLoan(c *gin.Context) {
	id, ok := idParam(c, "itemId")
	if !ok {
		return
	}
	res, err := h.Me.Renew(c.Request.Context(), userID(c), id)
	reply(c, res, err)
}

func (h *Handler) MyFines(c *gin.Context) {
	res, err := h.Me.Fines(c.Request.Context(), userID(c))
	reply(c, res, err)
}

func (h *Handler) MyReservations(c *gin.Context) {
	res, err := h.Me.Reservations(c.Request.Context(), userID(c))
	reply(c, res, err)
}

type reserveRequest struct {
	BookID int64 `json:"book_id" binding:"required"`
}

func (h *Handler) Reserve(c *gin.Context) {
	var req reserveRequest
	if !bind(c, &req) {
		return
	}
	res, err := h.Me.Reserve(c.Request.Context(), userID(c), req.BookID)
	reply(c, res, err, http.StatusCreated)
}

func (h *Handler) CancelReservation(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	reply(c, nil, h.Me.CancelReservation(c.Request.Context(), userID(c), id), http.StatusNoContent)
}
