#!/usr/bin/env python3
"""Đổ dữ liệu mẫu vào thư viện qua API (đi qua đúng nghiệp vụ: QĐ1, QĐ2, mã vạch, số thẻ…).

Chạy trên server (cạnh file .env của docker-compose.prod.yml):
    python3 scripts/seed-demo.py --base http://127.0.0.1:13080 --env .env --out demo-accounts.txt

- Đăng nhập bằng ADMIN_EMAIL / ADMIN_PASSWORD đọc từ file .env. Nếu đã đổi mật khẩu admin,
  thêm --ask-password để gõ mật khẩu hiện tại (không hiện trên màn hình).
- Không làm gì nếu thư viện đã có sách (tránh tạo trùng).
- Mật khẩu tạm của tài khoản mẫu chỉ ghi vào file --out (quyền 600), không in ra màn hình.
- Chỉ dùng thư viện chuẩn của Python 3.
"""

import argparse
import getpass
import http.cookiejar
import json
import os
import sys
import urllib.error
import urllib.request

CATEGORIES = [
    'Công nghệ thông tin', 'Văn học Việt Nam', 'Văn học nước ngoài', 'Kinh tế – Quản trị',
    'Kỹ năng sống', 'Khoa học', 'Thiếu nhi', 'Ngoại ngữ',
]

PUBLISHERS = [
    'NXB Trẻ', 'NXB Kim Đồng', 'NXB Văn học', 'NXB Hội Nhà văn', 'NXB Tổng hợp TP.HCM',
    'NXB Thế giới', 'NXB Lao động', 'NXB Khoa học và Kỹ thuật', 'NXB Đại học Quốc gia TP.HCM',
]

# (tên sách, [tác giả], thể loại, NXB, năm, số trang, giá, số cuốn, mô tả)
BOOKS = [
    ('Lập trình Go từ cơ bản đến nâng cao', ['Trần Minh Khoa'], 'Công nghệ thông tin', 'NXB Khoa học và Kỹ thuật', 2024, 412, 185000, 4,
     'Ngôn ngữ Go qua các ví dụ thực tế: kiểu dữ liệu, goroutine, kênh và cách tổ chức một dịch vụ web.'),
    ('Cấu trúc dữ liệu và giải thuật', ['Lê Thị Hồng Nhung', 'Phạm Quốc Bảo'], 'Công nghệ thông tin', 'NXB Đại học Quốc gia TP.HCM', 2022, 368, 145000, 5,
     'Danh sách, cây, đồ thị, sắp xếp và tìm kiếm, kèm bài tập có lời giải cho sinh viên năm hai.'),
    ('Nhập môn Công nghệ phần mềm', ['Nguyễn Văn Phúc'], 'Công nghệ thông tin', 'NXB Đại học Quốc gia TP.HCM', 2023, 296, 120000, 5,
     'Quy trình phát triển phần mềm, đặc tả yêu cầu, thiết kế, kiểm thử và quản lý dự án nhóm.'),
    ('Cơ sở dữ liệu quan hệ', ['Phạm Quốc Bảo'], 'Công nghệ thông tin', 'NXB Khoa học và Kỹ thuật', 2021, 334, 135000, 3,
     'Mô hình quan hệ, chuẩn hóa, SQL và giao dịch, minh họa bằng PostgreSQL.'),
    ('Mạng máy tính căn bản', ['Đỗ Thanh Tùng'], 'Công nghệ thông tin', 'NXB Khoa học và Kỹ thuật', 2020, 288, 115000, 2,
     'Mô hình TCP/IP, định tuyến, chia mạng con và cấu hình thiết bị qua các bài thực hành.'),
    ('Trí tuệ nhân tạo nhập môn', ['Trần Minh Khoa', 'Võ Ngọc Hân'], 'Công nghệ thông tin', 'NXB Trẻ', 2025, 352, 198000, 3,
     'Tìm kiếm, học máy và mạng nơ-ron giải thích bằng ngôn ngữ dễ hiểu cho người mới bắt đầu.'),
    ('Thiết kế giao diện người dùng', ['Võ Ngọc Hân'], 'Công nghệ thông tin', 'NXB Thế giới', 2023, 240, 165000, 1,
     'Nguyên tắc bố cục, chữ, màu và cách kiểm thử với người dùng thật.'),
    ('Truyện Kiều', ['Nguyễn Du'], 'Văn học Việt Nam', 'NXB Văn học', 2021, 260, 90000, 4,
     'Kiệt tác thơ lục bát kể về cuộc đời mười lăm năm lưu lạc của Thúy Kiều.'),
    ('Số đỏ', ['Vũ Trọng Phụng'], 'Văn học Việt Nam', 'NXB Văn học', 2022, 228, 75000, 3,
     'Tiểu thuyết trào phúng về con đường tiến thân của Xuân Tóc Đỏ giữa xã hội thành thị đầu thế kỷ XX.'),
    ('Chí Phèo và các truyện ngắn khác', ['Nam Cao'], 'Văn học Việt Nam', 'NXB Văn học', 2020, 312, 82000, 3,
     'Tuyển tập truyện ngắn hiện thực về số phận người nông dân và trí thức nghèo.'),
    ('Tắt đèn', ['Ngô Tất Tố'], 'Văn học Việt Nam', 'NXB Văn học', 2019, 196, 68000, 2,
     'Câu chuyện chị Dậu chạy vạy nộp sưu thuế, bức tranh nông thôn trước Cách mạng.'),
    ('Mắt biếc', ['Nguyễn Nhật Ánh'], 'Văn học Việt Nam', 'NXB Trẻ', 2023, 300, 110000, 4,
     'Mối tình đơn phương của Ngạn dành cho Hà Lan, trải dài từ làng Đo Đo ra thành phố.'),
    ('Tôi thấy hoa vàng trên cỏ xanh', ['Nguyễn Nhật Ánh'], 'Văn học Việt Nam', 'NXB Trẻ', 2024, 378, 125000, 5,
     'Tuổi thơ hai anh em Thiều và Tường ở một làng quê miền Trung nghèo.'),
    ('Nhà giả kim', ['Paulo Coelho'], 'Văn học nước ngoài', 'NXB Hội Nhà văn', 2022, 228, 79000, 4,
     'Hành trình của chàng chăn cừu Santiago đi tìm kho báu và ý nghĩa của ước mơ.'),
    ('Rừng Na Uy', ['Haruki Murakami'], 'Văn học nước ngoài', 'NXB Hội Nhà văn', 2021, 556, 150000, 2,
     'Ký ức của Toru Watanabe về tuổi trẻ, tình yêu và mất mát ở Tokyo cuối thập niên 1960.'),
    ('Hoàng tử bé', ['Antoine de Saint-Exupéry'], 'Văn học nước ngoài', 'NXB Kim Đồng', 2023, 112, 60000, 3,
     'Cuộc gặp giữa phi công và hoàng tử nhỏ đến từ tiểu tinh cầu B612.'),
    ('Ông già và biển cả', ['Ernest Hemingway'], 'Văn học nước ngoài', 'NXB Văn học', 2020, 132, 55000, 1,
     'Cuộc vật lộn ba ngày đêm của ông lão Santiago với con cá kiếm khổng lồ.'),
    ('Đắc nhân tâm', ['Dale Carnegie'], 'Kỹ năng sống', 'NXB Tổng hợp TP.HCM', 2024, 320, 96000, 5,
     'Những nguyên tắc giao tiếp và tạo thiện cảm vẫn được đọc rộng rãi sau gần một thế kỷ.'),
    ('Tư duy nhanh và chậm', ['Daniel Kahneman'], 'Kỹ năng sống', 'NXB Thế giới', 2022, 612, 249000, 2,
     'Hai hệ thống tư duy và những thiên kiến chi phối cách con người ra quyết định.'),
    ('Thói quen nguyên tử', ['James Clear'], 'Kỹ năng sống', 'NXB Thế giới', 2023, 336, 189000, 3,
     'Thay đổi nhỏ mỗi ngày tích lũy thành kết quả lớn: cách xây thói quen tốt và bỏ thói quen xấu.'),
    ('Cha giàu cha nghèo', ['Robert T. Kiyosaki'], 'Kinh tế – Quản trị', 'NXB Trẻ', 2021, 280, 105000, 3,
     'Bài học về tiền bạc và đầu tư qua câu chuyện hai người cha có cách nghĩ trái ngược.'),
    ('Từ tốt đến vĩ đại', ['Jim Collins'], 'Kinh tế – Quản trị', 'NXB Trẻ', 2022, 412, 168000, 2,
     'Nghiên cứu những công ty đã bứt phá từ mức khá lên xuất sắc và điểm chung của họ.'),
    ('Nguyên lý kế toán', ['Hoàng Thị Mai'], 'Kinh tế – Quản trị', 'NXB Lao động', 2024, 356, 132000, 4,
     'Phương trình kế toán, tài khoản, chứng từ và báo cáo tài chính cho sinh viên khối kinh tế.'),
    ('Marketing căn bản', ['Lý Gia Huy'], 'Kinh tế – Quản trị', 'NXB Lao động', 2023, 284, 118000, 3,
     'Nghiên cứu thị trường, định vị sản phẩm và bốn yếu tố của marketing hỗn hợp.'),
    ('Lược sử thời gian', ['Stephen Hawking'], 'Khoa học', 'NXB Trẻ', 2022, 280, 115000, 2,
     'Từ Vụ Nổ Lớn đến hố đen, giải thích những câu hỏi lớn của vũ trụ học cho người đọc phổ thông.'),
    ('Sapiens: Lược sử loài người', ['Yuval Noah Harari'], 'Khoa học', 'NXB Thế giới', 2021, 558, 239000, 3,
     'Lịch sử loài người qua ba cuộc cách mạng: nhận thức, nông nghiệp và khoa học.'),
    ('Gen: Lịch sử và tương lai của nhân loại', ['Siddhartha Mukherjee'], 'Khoa học', 'NXB Thế giới', 2020, 720, 299000, 1,
     'Câu chuyện khám phá gen, từ Mendel đến công nghệ chỉnh sửa gen ngày nay.'),
    ('Dế Mèn phiêu lưu ký', ['Tô Hoài'], 'Thiếu nhi', 'NXB Kim Đồng', 2024, 160, 58000, 4,
     'Chuyến phiêu lưu của chú Dế Mèn và những bài học về tình bạn, lòng dũng cảm.'),
    ('Cho tôi xin một vé đi tuổi thơ', ['Nguyễn Nhật Ánh'], 'Thiếu nhi', 'NXB Trẻ', 2025, 220, 85000, 3,
     'Thế giới tuổi thơ hồn nhiên nhìn qua mắt cậu bé Mùi và những người bạn.'),
    ('Ngữ pháp tiếng Anh thực hành', ['Bùi Thanh Thảo'], 'Ngoại ngữ', 'NXB Đại học Quốc gia TP.HCM', 2024, 420, 140000, 5,
     'Toàn bộ chủ điểm ngữ pháp kèm hơn một nghìn câu bài tập có đáp án.'),
    ('Luyện thi IELTS 6.5+', ['Bùi Thanh Thảo', 'Lý Gia Huy'], 'Ngoại ngữ', 'NXB Thế giới', 2025, 388, 210000, 2,
     'Chiến lược làm bài bốn kỹ năng và đề luyện tập theo định dạng mới.'),
    ('Tiếng Nhật cho người mới bắt đầu', ['Võ Ngọc Hân'], 'Ngoại ngữ', 'NXB Đại học Quốc gia TP.HCM', 2022, 264, 125000, 2,
     'Bảng chữ cái, từ vựng và mẫu câu giao tiếp hằng ngày, có ví dụ phát âm.'),
]

# (họ tên, email, ngày sinh, giới tính, điện thoại)
READERS = [
    ('Nguyễn Hoàng Anh', 'hoanganh@docgia.local', '2004-03-12', 'Nam', '0901000001'),
    ('Trần Thị Bảo Ngọc', 'baongoc@docgia.local', '2003-07-25', 'Nữ', '0901000002'),
    ('Lê Minh Châu', 'minhchau@docgia.local', '2005-01-08', 'Nữ', '0901000003'),
    ('Phạm Đức Duy', 'ducduy@docgia.local', '2002-11-30', 'Nam', '0901000004'),
    ('Võ Thị Thu Hà', 'thuha@docgia.local', '1998-05-17', 'Nữ', '0901000005'),
    ('Đặng Quốc Khánh', 'quockhanh@docgia.local', '2001-09-02', 'Nam', '0901000006'),
    ('Bùi Ngọc Lan', 'ngoclan@docgia.local', '1995-12-20', 'Nữ', '0901000007'),
    ('Huỳnh Tấn Phát', 'tanphat@docgia.local', '2004-06-14', 'Nam', '0901000008'),
]

STAFF = [('Phan Thị Thủy', 'thuthu@thuvien.local')]


class Api:
    """Client JSON nhỏ, giữ cookie phiên đăng nhập."""

    def __init__(self, base):
        self.base = base.rstrip('/') + '/api/v1'
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))

    def call(self, method, path, body=None):
        data = json.dumps(body).encode() if body is not None else None
        req = urllib.request.Request(self.base + path, data=data, method=method,
                                     headers={'Content-Type': 'application/json'})
        try:
            with self.opener.open(req, timeout=30) as resp:
                raw = resp.read()
                return json.loads(raw) if raw else None
        except urllib.error.HTTPError as err:
            detail = err.read().decode(errors='replace')
            raise SystemExit(f'{method} {path} lỗi {err.code}: {detail}') from None

    def login(self, email, password):
        self.call('POST', '/auth/login', {'email': email, 'password': password})


def read_env(path):
    env = {}
    with open(path, encoding='utf-8') as f:
        for line in f:
            line = line.strip()
            if line and not line.startswith('#') and '=' in line:
                k, v = line.split('=', 1)
                env[k.strip()] = v.strip()
    return env


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--base', default='http://127.0.0.1:13080')
    ap.add_argument('--env', default='.env')
    ap.add_argument('--out', default='demo-accounts.txt')
    ap.add_argument('--ask-password', action='store_true', help='hỏi mật khẩu admin thay vì đọc từ .env')
    args = ap.parse_args()

    env = read_env(args.env)
    admin = Api(args.base)
    password = getpass.getpass(f"Mật khẩu của {env['ADMIN_EMAIL']}: ") if args.ask_password else env['ADMIN_PASSWORD']
    admin.login(env['ADMIN_EMAIL'], password)

    if admin.call('GET', '/admin/books?page_size=1')['meta']['total'] > 0:
        print('Thư viện đã có sách, không đổ thêm dữ liệu mẫu.')
        return

    # Danh mục
    cat = {n: admin.call('POST', '/admin/categories', {'name': n})['id'] for n in CATEGORIES}
    pub = {n: admin.call('POST', '/admin/publishers', {'name': n})['id'] for n in PUBLISHERS}
    names = sorted({a for b in BOOKS for a in b[1]})
    aut = {n: admin.call('POST', '/admin/authors', {'name': n})['id'] for n in names}

    # Đầu sách + cuốn sách
    books = {}
    for title, authors, category, publisher, year, pages, price, count, desc in BOOKS:
        book = admin.call('POST', '/admin/books', {
            'title': title, 'isbn': None, 'category_id': cat[category], 'publisher_id': pub[publisher],
            'publish_year': year, 'pages': pages, 'price': price, 'description': desc,
            'author_ids': [aut[a] for a in authors],
        })
        copies = admin.call('POST', f"/admin/books/{book['id']}/copies", {'count': count})
        books[title] = {'id': book['id'], 'barcodes': [c['barcode'] for c in copies]}

    # Độc giả + thủ thư (mật khẩu tạm chỉ ghi ra file)
    accounts, readers = [], []
    for full_name, email, dob, gender, phone in READERS:
        r = admin.call('POST', '/admin/readers', {
            'full_name': full_name, 'email': email, 'date_of_birth': dob, 'gender': gender,
            'phone': phone, 'address': 'TP. Hồ Chí Minh',
        })
        readers.append({'id': r['reader']['id'], 'card': r['reader']['card_no'], 'email': email,
                        'password': r['temp_password']})
        accounts.append(('Độc giả', full_name, email, r['reader']['card_no'], r['temp_password']))
    for full_name, email in STAFF:
        s = admin.call('POST', '/admin/staff', {'email': email, 'full_name': full_name, 'role_ids': []})
        accounts.append(('Thủ thư', full_name, email, '', s['temp_password']))

    def take(title):
        return books[title]['barcodes'].pop(0)

    # Mượn sách: vài phiếu đang mượn; cuốn duy nhất của một số đầu sách được mượn hết để có thể đặt giữ
    loans = [
        (0, ['Mắt biếc', 'Nhà giả kim']),
        (1, ['Cấu trúc dữ liệu và giải thuật', 'Nhập môn Công nghệ phần mềm', 'Sapiens: Lược sử loài người']),
        (2, ['Thiết kế giao diện người dùng']),
        (3, ['Ông già và biển cả', 'Đắc nhân tâm']),
        (4, ['Gen: Lịch sử và tương lai của nhân loại', 'Tư duy nhanh và chậm']),
        (5, ['Cơ sở dữ liệu quan hệ', 'Truyện Kiều']),
        (6, ['Hoàng tử bé']),
    ]
    borrowed = {}
    for idx, titles in loans:
        barcodes = [take(t) for t in titles]
        admin.call('POST', '/admin/loans', {'card_no': readers[idx]['card'], 'barcodes': barcodes})
        borrowed[idx] = dict(zip(titles, barcodes))

    # Trả sách: một cuốn bình thường, một cuốn bị hư (phát sinh phạt), rồi thu một phần tiền phạt
    admin.call('POST', '/admin/returns', {'items': [
        {'barcode': borrowed[3]['Đắc nhân tâm'], 'condition': 'normal', 'damage_fee': 0},
        {'barcode': borrowed[5]['Truyện Kiều'], 'condition': 'damaged', 'damage_fee': 30000},
    ]})
    admin.call('POST', '/admin/payments', {'reader_id': readers[5]['id'], 'amount': 10000})

    # Đặt giữ sách đang hết (độc giả tự đặt qua tài khoản của mình)
    holds = [(7, 'Thiết kế giao diện người dùng'), (0, 'Ông già và biển cả'), (3, 'Gen: Lịch sử và tương lai của nhân loại')]
    for idx, title in holds:
        reader = Api(args.base)
        reader.login(readers[idx]['email'], readers[idx]['password'])
        reader.call('POST', '/me/reservations', {'book_id': books[title]['id']})

    old = os.umask(0o077)
    try:
        with open(args.out, 'w', encoding='utf-8') as f:
            f.write('# Tài khoản mẫu (mật khẩu tạm, phải đổi ở lần đăng nhập đầu). Không chia sẻ công khai.\n')
            for kind, full_name, email, card, password in accounts:
                f.write(f'{kind}\t{full_name}\t{email}\t{card}\t{password}\n')
    finally:
        os.umask(old)

    stats = admin.call('GET', '/admin/dashboard')
    print(f"Đã tạo {len(CATEGORIES)} thể loại, {len(PUBLISHERS)} NXB, {len(names)} tác giả, "
          f"{stats['titles']} đầu sách ({stats['copies']} cuốn), {stats['readers']} độc giả, 1 thủ thư.")
    debt = f"{stats['total_debt']:,}".replace(',', '.')
    print(f"Đang cho mượn {stats['active_loans']} cuốn, {stats['waiting_reservations']} lượt chờ đặt giữ, "
          f'nợ phạt {debt} đ.')
    print(f'Mật khẩu tạm của tài khoản mẫu: {os.path.abspath(args.out)}')


if __name__ == '__main__':
    sys.exit(main())
