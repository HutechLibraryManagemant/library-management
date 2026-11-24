-- Giá trị mặc định của QĐ1–QĐ4; quản trị viên sửa được (QĐ6)
INSERT INTO settings (key, value, description) VALUES
    ('reader_min_age',     '18',   'QĐ1: tuổi tối thiểu của độc giả'),
    ('reader_max_age',     '55',   'QĐ1: tuổi tối đa của độc giả'),
    ('card_valid_months',  '6',    'QĐ1: số tháng thẻ có giá trị'),
    ('max_book_age_years', '8',    'QĐ2: chỉ nhận sách xuất bản trong số năm này'),
    ('max_loans',          '5',    'QĐ3: số cuốn được mượn cùng lúc'),
    ('loan_days',          '14',   'QĐ3: số ngày mượn'),
    ('max_renewals',       '1',    'QĐ3: số lần gia hạn tối đa'),
    ('renew_days',         '7',    'QĐ3: số ngày mỗi lần gia hạn'),
    ('fine_per_day',       '1000', 'QĐ4: tiền phạt trễ hạn mỗi ngày mỗi cuốn (đồng)');
