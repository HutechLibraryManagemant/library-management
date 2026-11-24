-- YC16: thu phí mượn sách qua cổng VNPay tại quầy (QĐ9)
--
-- Khi phí mượn > 0, quầy lập "phiếu thanh toán" thay vì phiếu mượn. Các cuốn trong
-- phiếu được giữ (trạng thái 'borrowed') tới khi VNPay báo kết quả; trả xong thì
-- mới lập phiếu mượn (loan_id), hủy/thất bại/hết hạn thì trả cuốn về như cũ.
CREATE TABLE borrow_payments (
    id             BIGSERIAL PRIMARY KEY,
    txn_ref        VARCHAR(20) NOT NULL UNIQUE, -- mã giao dịch gửi VNPay (vnp_TxnRef)
    reader_id      BIGINT      NOT NULL REFERENCES readers (id),
    librarian_id   BIGINT      NOT NULL REFERENCES users (id),
    amount         INTEGER     NOT NULL CHECK (amount > 0),
    status         VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'paid', 'failed', 'cancelled', 'expired')),
    pay_url        TEXT        NOT NULL,
    loan_id        BIGINT      REFERENCES loans (id),
    bank_code      VARCHAR(20),
    gateway_txn_no VARCHAR(30),                 -- mã giao dịch phía VNPay (vnp_TransactionNo)
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at     TIMESTAMPTZ NOT NULL,
    paid_at        TIMESTAMPTZ,
    CHECK ((status = 'paid') = (loan_id IS NOT NULL))
);

CREATE INDEX ix_borrow_payments_pending ON borrow_payments (expires_at) WHERE status = 'pending';

CREATE TABLE borrow_payment_items (
    payment_id     BIGINT NOT NULL REFERENCES borrow_payments (id),
    copy_id        BIGINT NOT NULL REFERENCES book_copies (id),
    -- lượt đặt giữ đã dùng cho cuốn này (YC14), để trả lại cho người đặt nếu không thanh toán
    reservation_id BIGINT REFERENCES reservations (id),
    PRIMARY KEY (payment_id, copy_id)
);

INSERT INTO settings (key, value, description) VALUES
    ('borrow_fee', '5000', 'QĐ9: phí mượn mỗi cuốn (đồng), 0 = không thu phí');
