-- YC14: đặt giữ sách đang được mượn

-- Cuốn sách được giữ cho người đặt chuyển sang trạng thái 'reserved'
ALTER TABLE book_copies DROP CONSTRAINT book_copies_status_check;
ALTER TABLE book_copies ADD CONSTRAINT book_copies_status_check
    CHECK (status IN ('available', 'borrowed', 'reserved', 'damaged', 'lost'));

CREATE TABLE reservations (
    id         BIGSERIAL PRIMARY KEY,
    reader_id  BIGINT      NOT NULL REFERENCES readers (id),
    book_id    BIGINT      NOT NULL REFERENCES books (id),
    copy_id    BIGINT      REFERENCES book_copies (id),
    status     VARCHAR(20) NOT NULL DEFAULT 'waiting'
        CHECK (status IN ('waiting', 'ready', 'fulfilled', 'cancelled', 'expired')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    ready_at   TIMESTAMPTZ,
    expires_at DATE
);

-- mỗi độc giả chỉ có một lượt đặt giữ đang mở cho một đầu sách
CREATE UNIQUE INDEX uq_open_reservation ON reservations (reader_id, book_id)
    WHERE status IN ('waiting', 'ready');

-- mỗi cuốn chỉ được giữ cho một lượt đặt
CREATE UNIQUE INDEX uq_ready_copy ON reservations (copy_id) WHERE status = 'ready';

INSERT INTO permissions (code, name, module)
VALUES ('self:reserve', 'Đặt giữ sách đang được mượn', 'Cá nhân');

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.code = 'reader' AND p.code = 'self:reserve';

INSERT INTO settings (key, value, description) VALUES
    ('hold_days',        '3', 'YC14: số ngày giữ sách cho người đã đặt'),
    ('max_reservations', '3', 'YC14: số lượt đặt giữ đang mở tối đa của một độc giả');
