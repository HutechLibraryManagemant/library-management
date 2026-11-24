DELETE FROM settings WHERE key IN ('hold_days', 'max_reservations');
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code = 'self:reserve');
DELETE FROM permissions WHERE code = 'self:reserve';
DROP TABLE IF EXISTS reservations;
UPDATE book_copies SET status = 'available' WHERE status = 'reserved';
ALTER TABLE book_copies DROP CONSTRAINT book_copies_status_check;
ALTER TABLE book_copies ADD CONSTRAINT book_copies_status_check
    CHECK (status IN ('available', 'borrowed', 'damaged', 'lost'));
