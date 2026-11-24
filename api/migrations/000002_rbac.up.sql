-- RBAC: tài khoản → vai trò → quyền (xem docs/DESIGN.md, mục Phân quyền RBAC)

CREATE TABLE roles (
    id          BIGSERIAL PRIMARY KEY,
    code        VARCHAR(50)  NOT NULL UNIQUE,
    name        VARCHAR(100) NOT NULL,
    description VARCHAR(255),
    is_system   BOOLEAN      NOT NULL DEFAULT FALSE
);

CREATE TABLE permissions (
    id     BIGSERIAL PRIMARY KEY,
    code   VARCHAR(50)  NOT NULL UNIQUE,
    name   VARCHAR(100) NOT NULL,
    module VARCHAR(50)  NOT NULL
);

CREATE TABLE user_roles (
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id BIGINT NOT NULL REFERENCES roles (id),
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE role_permissions (
    role_id       BIGINT NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission_id BIGINT NOT NULL REFERENCES permissions (id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

INSERT INTO roles (code, name, description, is_system) VALUES
    ('admin',     'Quản trị viên', 'Toàn quyền nghiệp vụ và hệ thống',  TRUE),
    ('librarian', 'Thủ thư',       'Sách, độc giả, mượn trả, thu phạt', TRUE),
    ('reader',    'Độc giả',       'Tự phục vụ ở khu độc giả',          TRUE);

-- Danh sách phải khớp với api/internal/domain/perm/perm.go
INSERT INTO permissions (code, name, module) VALUES
    ('self:read',      'Xem thẻ, sách đang mượn, lịch sử, tiền phạt của mình', 'Cá nhân'),
    ('self:renew',     'Gia hạn mượn online',                                  'Cá nhân'),
    ('admin:access',   'Vào khu quản trị, xem Dashboard',                      'Khu quản trị'),
    ('book:manage',    'Thêm, sửa, xóa đầu sách và cuốn sách',                 'Sách'),
    ('catalog:manage', 'Quản lý thể loại, tác giả, NXB',                       'Sách'),
    ('reader:read',    'Xem danh sách và hồ sơ độc giả',                       'Độc giả'),
    ('reader:create',  'Lập thẻ độc giả',                                      'Độc giả'),
    ('card:manage',    'Gia hạn, khóa/mở thẻ',                                 'Độc giả'),
    ('loan:create',    'Cho mượn sách',                                        'Mượn trả'),
    ('loan:return',    'Nhận trả sách, lập phiếu phạt',                        'Mượn trả'),
    ('fine:collect',   'Lập phiếu thu tiền phạt',                              'Phạt'),
    ('report:view',    'Xem báo cáo',                                          'Báo cáo'),
    ('setting:read',   'Xem quy định',                                         'Quy định'),
    ('setting:update', 'Sửa quy định',                                         'Quy định'),
    ('user:manage',    'Tạo, khóa, đặt lại mật khẩu tài khoản nhân viên',      'Hệ thống'),
    ('role:manage',    'Tạo/sửa/xóa vai trò, chọn quyền, gán vai trò',         'Hệ thống');

-- admin: mọi quyền trừ nhóm cá nhân
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r CROSS JOIN permissions p
WHERE r.code = 'admin' AND p.code NOT LIKE 'self:%';

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r JOIN permissions p ON p.code IN (
    'admin:access', 'book:manage', 'catalog:manage', 'reader:read', 'reader:create',
    'card:manage', 'loan:create', 'loan:return', 'fine:collect', 'report:view', 'setting:read')
WHERE r.code = 'librarian';

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r JOIN permissions p ON p.code IN ('self:read', 'self:renew')
WHERE r.code = 'reader';
