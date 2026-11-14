-- 14 bảng nghiệp vụ (xem docs/DESIGN.md, mục Thiết kế dữ liệu)

CREATE TABLE users (
    id                   BIGSERIAL PRIMARY KEY,
    email                VARCHAR(255) NOT NULL UNIQUE,
    password_hash        VARCHAR(100) NOT NULL,
    full_name            VARCHAR(100) NOT NULL,
    is_active            BOOLEAN      NOT NULL DEFAULT TRUE,
    must_change_password BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at           TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE categories (
    id   BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE
);

CREATE TABLE publishers (
    id      BIGSERIAL PRIMARY KEY,
    name    VARCHAR(150) NOT NULL,
    address VARCHAR(255)
);

CREATE TABLE authors (
    id   BIGSERIAL PRIMARY KEY,
    name VARCHAR(150) NOT NULL
);

CREATE TABLE books (
    id           BIGSERIAL PRIMARY KEY,
    isbn         VARCHAR(17) UNIQUE,
    title        VARCHAR(255) NOT NULL,
    category_id  BIGINT       NOT NULL REFERENCES categories (id),
    publisher_id BIGINT       REFERENCES publishers (id),
    publish_year SMALLINT     NOT NULL,
    pages        INTEGER      CHECK (pages > 0),
    price        INTEGER      NOT NULL DEFAULT 0 CHECK (price >= 0),
    description  TEXT,
    cover_url    VARCHAR(500)
);

CREATE TABLE book_authors (
    book_id   BIGINT NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    author_id BIGINT NOT NULL REFERENCES authors (id),
    PRIMARY KEY (book_id, author_id)
);

CREATE TABLE book_copies (
    id          BIGSERIAL PRIMARY KEY,
    book_id     BIGINT      NOT NULL REFERENCES books (id),
    barcode     VARCHAR(20) NOT NULL UNIQUE,
    status      VARCHAR(20) NOT NULL DEFAULT 'available'
        CHECK (status IN ('available', 'borrowed', 'damaged', 'lost')),
    received_at DATE        NOT NULL DEFAULT CURRENT_DATE
);

CREATE TABLE readers (
    id            BIGSERIAL PRIMARY KEY,
    user_id       BIGINT NOT NULL UNIQUE REFERENCES users (id),
    date_of_birth DATE   NOT NULL,
    gender        VARCHAR(10),
    phone         VARCHAR(15),
    address       VARCHAR(255)
);

CREATE TABLE library_cards (
    id         BIGSERIAL PRIMARY KEY,
    card_no    VARCHAR(20) NOT NULL UNIQUE,
    reader_id  BIGINT      NOT NULL REFERENCES readers (id),
    issued_by  BIGINT      NOT NULL REFERENCES users (id),
    issued_at  DATE        NOT NULL DEFAULT CURRENT_DATE,
    expires_at DATE        NOT NULL,
    status     VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'locked', 'replaced')),
    CHECK (expires_at > issued_at)
);

-- mỗi độc giả chỉ có một thẻ đang hiệu lực
CREATE UNIQUE INDEX uq_active_card ON library_cards (reader_id) WHERE status = 'active';

CREATE TABLE loans (
    id           BIGSERIAL PRIMARY KEY,
    reader_id    BIGINT      NOT NULL REFERENCES readers (id),
    librarian_id BIGINT      NOT NULL REFERENCES users (id),
    borrowed_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE loan_items (
    id               BIGSERIAL PRIMARY KEY,
    loan_id          BIGINT   NOT NULL REFERENCES loans (id),
    copy_id          BIGINT   NOT NULL REFERENCES book_copies (id),
    due_date         DATE     NOT NULL,
    renew_count      SMALLINT NOT NULL DEFAULT 0,
    returned_at      TIMESTAMPTZ,
    received_by      BIGINT REFERENCES users (id),
    return_condition VARCHAR(20)
        CHECK (return_condition IN ('normal', 'damaged', 'lost'))
);

-- một cuốn sách không thể có hai lượt mượn chưa trả
CREATE UNIQUE INDEX uq_open_loan_item ON loan_items (copy_id) WHERE returned_at IS NULL;

CREATE TABLE fines (
    id           BIGSERIAL PRIMARY KEY,
    loan_item_id BIGINT      NOT NULL REFERENCES loan_items (id),
    reason       VARCHAR(20) NOT NULL CHECK (reason IN ('late', 'damaged', 'lost')),
    amount       INTEGER     NOT NULL CHECK (amount > 0),
    created_by   BIGINT      NOT NULL REFERENCES users (id),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE payments (
    id           BIGSERIAL PRIMARY KEY,
    reader_id    BIGINT      NOT NULL REFERENCES readers (id),
    amount       INTEGER     NOT NULL CHECK (amount > 0),
    collected_by BIGINT      NOT NULL REFERENCES users (id),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE settings (
    key         VARCHAR(50)  PRIMARY KEY,
    value       VARCHAR(100) NOT NULL,
    description VARCHAR(255)
);
