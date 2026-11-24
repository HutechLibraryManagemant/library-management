DELETE FROM settings WHERE key = 'borrow_fee';
-- cuốn đang giữ chờ thanh toán thì trả về kệ
UPDATE book_copies SET status = 'available' WHERE id IN (
    SELECT bpi.copy_id FROM borrow_payment_items bpi
    JOIN borrow_payments bp ON bp.id = bpi.payment_id WHERE bp.status = 'pending');
DROP TABLE IF EXISTS borrow_payment_items;
DROP TABLE IF EXISTS borrow_payments;
