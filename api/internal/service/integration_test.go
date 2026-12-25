package service

// Test tích hợp chạy trên PostgreSQL thật (database riêng library_test).
// Bỏ qua khi chưa đặt TEST_DATABASE_URL. Mã TCxx khớp bảng test case trong docs/DESIGN.md.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"
	_ "time/tzdata"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/database"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/repository"
)

var (
	testDB *gorm.DB
	clock  time.Time
)

func TestMain(m *testing.M) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url != "" {
		loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
		if err != nil {
			panic(err)
		}
		time.Local = loc
		if err := database.Migrate(url); err != nil {
			panic(fmt.Sprintf("migrate test db: %v", err))
		}
		if testDB, err = database.Open(url); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}

type fixture struct {
	ctx         context.Context
	users       *repository.UserRepo
	perms       *PermissionService
	catalog     *CatalogService
	readers     *ReaderService
	loans       *LoanService
	fines       *FineService
	me          *MeService
	reports     *ReportService
	settings    *SettingService
	staff       *StaffService
	roles       *RoleService
	librarianID int64
	categoryID  int64
}

func setup(t *testing.T) *fixture {
	t.Helper()
	if testDB == nil {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	must(t, testDB.Exec(`TRUNCATE users, categories, publishers, authors, books, book_authors, book_copies,
		readers, library_cards, loans, loan_items, fines, payments, reservations, user_roles,
		borrow_payments, borrow_payment_items RESTART IDENTITY CASCADE`).Error)
	must(t, testDB.Exec("DELETE FROM roles WHERE NOT is_system").Error)
	defaults := map[string]string{
		"reader_min_age": "18", "reader_max_age": "55", "card_valid_months": "6", "max_book_age_years": "8",
		"max_loans": "5", "loan_days": "14", "max_renewals": "1", "renew_days": "7", "fine_per_day": "1000",
		"hold_days": "3", "max_reservations": "3", "borrow_fee": "0",
	}
	for k, v := range defaults {
		must(t, testDB.Exec("UPDATE settings SET value = ? WHERE key = ?", v, k).Error)
	}

	clock = time.Date(2026, 11, 14, 10, 0, 0, 0, time.Local)
	base := Base{DB: testDB, Now: func() time.Time { return clock }}
	users := repository.NewUserRepo(testDB)
	perms := NewPermissionService(users)
	f := &fixture{
		ctx: context.Background(), users: users, perms: perms,
		catalog: &CatalogService{base}, readers: &ReaderService{base}, loans: &LoanService{base, testVNPay},
		fines: &FineService{base}, me: &MeService{base}, reports: &ReportService{base},
		settings: &SettingService{base}, staff: &StaffService{base, perms}, roles: &RoleService{base, perms},
	}
	lib := &domain.User{Email: "thuthu@test.local", PasswordHash: "x", FullName: "Thủ Thư", IsActive: true}
	must(t, users.CreateWithRole(f.ctx, lib, domain.RoleLibrarian))
	f.librarianID = lib.ID
	cat, err := f.catalog.SaveNamed(f.ctx, "categories", 0, NamedInput{Name: "Tin học"})
	must(t, err)
	f.categoryID = cat.ID
	return f
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var appErr *domain.AppError
	if !errors.As(err, &appErr) || appErr.Code != code {
		t.Fatalf("lỗi = %v, muốn mã %s", err, code)
	}
}

func (f *fixture) reader(t *testing.T, name string) *ReaderRow {
	t.Helper()
	res, err := f.readers.Create(f.ctx, ReaderInput{
		FullName: name, Email: fmt.Sprintf("%d@test.local", time.Now().UnixNano()),
		DateOfBirth: domain.NewDate(time.Date(2004, 5, 12, 0, 0, 0, 0, time.UTC)),
	}, f.librarianID)
	must(t, err)
	return res.Reader
}

// book tạo đầu sách giá price với n cuốn, trả id và mã vạch.
func (f *fixture) book(t *testing.T, title string, price, n int) (int64, []string) {
	t.Helper()
	b, err := f.catalog.SaveBook(f.ctx, 0, BookInput{Title: title, CategoryID: f.categoryID, PublishYear: 2024, Price: price})
	must(t, err)
	copies, err := f.catalog.AddCopies(f.ctx, b.ID, n)
	must(t, err)
	codes := []string{}
	for _, c := range copies {
		codes = append(codes, c.Barcode)
	}
	return b.ID, codes
}

func (f *fixture) borrow(r *ReaderRow, barcodes ...string) (*LoanResult, error) {
	return f.loans.Borrow(f.ctx, BorrowInput{CardNo: *r.CardNo, Barcodes: barcodes}, f.librarianID)
}

func (f *fixture) giveBack(barcode, condition string, fee int) (*ReturnResult, error) {
	return f.loans.Return(f.ctx, ReturnInput{Items: []ReturnItemInput{{Barcode: barcode, Condition: condition, DamageFee: fee}}}, f.librarianID)
}

func (f *fixture) copyStatus(t *testing.T, barcode string) string {
	t.Helper()
	var s string
	must(t, testDB.Raw("SELECT status FROM book_copies WHERE barcode = ?", barcode).Scan(&s).Error)
	return s
}

// ---------- Lập thẻ (YC02, QĐ1) ----------

func TestCreateReaderIssuesCard(t *testing.T) {
	f := setup(t)
	res, err := f.readers.Create(f.ctx, ReaderInput{FullName: "Lê Văn A", Email: "a@test.local",
		DateOfBirth: domain.NewDate(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))}, f.librarianID)
	must(t, err)
	r := res.Reader
	if r.CardNo == nil || *r.CardNo != "TV000001" || *r.CardStatus != "active" {
		t.Fatalf("thẻ = %v %v", r.CardNo, r.CardStatus)
	}
	if got := r.CardExpiresAt.String(); got != "2027-05-14" {
		t.Fatalf("hạn thẻ = %s, muốn 2027-05-14 (6 tháng)", got)
	}
	if len(res.TempPassword) != 10 {
		t.Fatalf("mật khẩu tạm = %q", res.TempPassword)
	}
	_, err = f.readers.Create(f.ctx, ReaderInput{FullName: "Trùng", Email: "A@test.local",
		DateOfBirth: domain.NewDate(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))}, f.librarianID)
	wantCode(t, err, "EMAIL_TAKEN")
}

func TestTC11ReaderAge(t *testing.T) {
	f := setup(t)
	_, err := f.readers.Create(f.ctx, ReaderInput{FullName: "Nhỏ tuổi", Email: "kid@test.local",
		DateOfBirth: domain.NewDate(time.Date(2009, 11, 15, 0, 0, 0, 0, time.UTC))}, f.librarianID) // 16 tuổi
	wantCode(t, err, "READER_AGE_INVALID")
	_, err = f.readers.Create(f.ctx, ReaderInput{FullName: "Vừa 18", Email: "18@test.local",
		DateOfBirth: domain.NewDate(time.Date(2008, 11, 14, 0, 0, 0, 0, time.UTC))}, f.librarianID) // tròn 18 hôm nay
	must(t, err)
}

func TestCardRenewAndLock(t *testing.T) {
	f := setup(t)
	r := f.reader(t, "Độc giả")
	clock = clock.AddDate(0, 2, 0)
	r2, err := f.readers.RenewCard(f.ctx, r.ID)
	must(t, err)
	if got := r2.CardExpiresAt.String(); got != "2027-07-14" {
		t.Fatalf("hạn sau gia hạn = %s, muốn 2027-07-14", got)
	}
	_, err = f.readers.SetCardStatus(f.ctx, *r.CardID, "locked")
	must(t, err)
	_, err = f.readers.RenewCard(f.ctx, r.ID)
	wantCode(t, err, "CARD_LOCKED")
	_, bc := f.book(t, "Go", 100000, 1)
	_, err = f.borrow(r, bc[0])
	wantCode(t, err, "CARD_LOCKED")
}

// ---------- Sách (YC04, QĐ2) ----------

func TestBookYearRuleAndISBN(t *testing.T) {
	f := setup(t)
	_, err := f.catalog.SaveBook(f.ctx, 0, BookInput{Title: "Cũ", CategoryID: f.categoryID, PublishYear: 2017})
	wantCode(t, err, "BOOK_TOO_OLD")
	isbn := "978-604-1"
	_, err = f.catalog.SaveBook(f.ctx, 0, BookInput{Title: "Mới", CategoryID: f.categoryID, PublishYear: 2018, ISBN: &isbn})
	must(t, err)
	_, err = f.catalog.SaveBook(f.ctx, 0, BookInput{Title: "Trùng", CategoryID: f.categoryID, PublishYear: 2020, ISBN: &isbn})
	wantCode(t, err, "ISBN_TAKEN")
}

func TestSearchBooks(t *testing.T) {
	f := setup(t)
	a, err := f.catalog.SaveNamed(f.ctx, "authors", 0, NamedInput{Name: "Nguyễn Văn Code"})
	must(t, err)
	b, err := f.catalog.SaveBook(f.ctx, 0, BookInput{Title: "Lập trình Go", CategoryID: f.categoryID,
		PublishYear: 2024, AuthorIDs: []int64{a.ID}})
	must(t, err)
	_, err = f.catalog.AddCopies(f.ctx, b.ID, 2)
	must(t, err)
	f.book(t, "Cấu trúc dữ liệu", 0, 1)
	for _, q := range []string{"go", "Nguyễn Văn", "tin học"} {
		res, err := f.catalog.SearchBooks(f.ctx, BookFilter{Q: q}, NewPage(1, 20))
		must(t, err)
		if q != "tin học" && (res.Meta.Total != 1 || res.Data[0].AvailableCopies != 2) {
			t.Fatalf("tìm %q: %+v", q, res)
		}
		if q == "tin học" && res.Meta.Total != 2 {
			t.Fatalf("tìm theo thể loại: %d kết quả", res.Meta.Total)
		}
	}
}

// ---------- Cho mượn (YC06, QĐ3) ----------

func TestTC01TC02CardExpiry(t *testing.T) {
	f := setup(t)
	r := f.reader(t, "Độc giả")
	_, bc := f.book(t, "Go", 100000, 2)
	today := domain.Today(clock)
	must(t, testDB.Exec("UPDATE library_cards SET issued_at = ?, expires_at = ? WHERE id = ?",
		today.AddMonths(-6), today.AddDays(-1), *r.CardID).Error)
	_, err := f.borrow(r, bc[0])
	wantCode(t, err, "CARD_EXPIRED")
	must(t, testDB.Exec("UPDATE library_cards SET expires_at = ? WHERE id = ?", today, *r.CardID).Error)
	_, err = f.borrow(r, bc[0])
	must(t, err)
}

func TestTC03TC04LoanLimit(t *testing.T) {
	f := setup(t)
	r := f.reader(t, "Độc giả")
	_, bc := f.book(t, "Go", 100000, 7)
	res, err := f.borrow(r, bc[:4]...)
	must(t, err)
	if res.Items[0].DueDate.String() != "2026-11-28" {
		t.Fatalf("hạn trả = %s, muốn 2026-11-28 (14 ngày)", res.Items[0].DueDate)
	}
	_, err = f.borrow(r, bc[4], bc[5])
	wantCode(t, err, "LOAN_LIMIT_EXCEEDED")
	_, err = f.borrow(r, bc[4])
	must(t, err)
}

func TestTC05HasOverdue(t *testing.T) {
	f := setup(t)
	r := f.reader(t, "Độc giả")
	_, bc := f.book(t, "Go", 100000, 2)
	_, err := f.borrow(r, bc[0])
	must(t, err)
	clock = clock.AddDate(0, 0, 15)
	_, err = f.borrow(r, bc[1])
	wantCode(t, err, "HAS_OVERDUE")
}

func TestTC06CopyNotAvailable(t *testing.T) {
	f := setup(t)
	a, b := f.reader(t, "A"), f.reader(t, "B")
	_, bc := f.book(t, "Go", 100000, 1)
	_, err := f.borrow(a, bc[0])
	must(t, err)
	_, err = f.borrow(b, bc[0])
	wantCode(t, err, "COPY_NOT_AVAILABLE")
	_, err = f.borrow(b, "KHONG-CO")
	wantCode(t, err, "COPY_NOT_FOUND")
}

func TestTC07ConcurrentBorrow(t *testing.T) {
	f := setup(t)
	_, bc := f.book(t, "Go", 100000, 1)
	readers := []*ReaderRow{f.reader(t, "A"), f.reader(t, "B"), f.reader(t, "C"), f.reader(t, "D")}
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for _, r := range readers {
		wg.Add(1)
		go func(r *ReaderRow) {
			defer wg.Done()
			if _, err := f.borrow(r, bc[0]); err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}(r)
	}
	wg.Wait()
	if ok != 1 {
		t.Fatalf("%d phiếu mượn cùng một cuốn, muốn đúng 1", ok)
	}
}

// ---------- Nhận trả, phạt (YC07, QĐ4) ----------

func TestTC08TC09TC10Return(t *testing.T) {
	f := setup(t)
	r := f.reader(t, "Độc giả")
	_, bc := f.book(t, "Go", 120000, 3)
	_, err := f.borrow(r, bc...)
	must(t, err)

	res, err := f.giveBack(bc[0], "normal", 0)
	must(t, err)
	if res.TotalFines != 0 || f.copyStatus(t, bc[0]) != "available" {
		t.Fatalf("trả đúng hạn: phạt %d, trạng thái %s", res.TotalFines, f.copyStatus(t, bc[0]))
	}

	clock = clock.AddDate(0, 0, 17) // hạn 28/11, trả 01/12 → trễ 3 ngày
	res, err = f.giveBack(bc[1], "normal", 0)
	must(t, err)
	if res.Items[0].DaysLate != 3 || res.TotalFines != 3000 {
		t.Fatalf("trễ 3 ngày: %+v", res.Items[0])
	}

	res, err = f.giveBack(bc[2], "lost", 0)
	must(t, err)
	if res.TotalFines != 3000+120000 || f.copyStatus(t, bc[2]) != "lost" {
		t.Fatalf("báo mất: phạt %d, trạng thái %s", res.TotalFines, f.copyStatus(t, bc[2]))
	}
	_, err = f.giveBack(bc[2], "normal", 0)
	wantCode(t, err, "NO_OPEN_LOAN")

	info, err := f.me.Fines(f.ctx, r.UserID)
	must(t, err)
	if info.Debt != 126000 || len(info.Fines) != 3 {
		t.Fatalf("nợ = %d, %d phiếu phạt", info.Debt, len(info.Fines))
	}
}

func TestDamagedNeedsFee(t *testing.T) {
	f := setup(t)
	r := f.reader(t, "Độc giả")
	_, bc := f.book(t, "Go", 120000, 1)
	_, err := f.borrow(r, bc[0])
	must(t, err)
	_, err = f.giveBack(bc[0], "damaged", 0)
	wantCode(t, err, "BAD_REQUEST")
	res, err := f.giveBack(bc[0], "damaged", 20000)
	must(t, err)
	if res.TotalFines != 20000 || f.copyStatus(t, bc[0]) != "damaged" {
		t.Fatalf("hư sách: %+v", res)
	}
}

// ---------- Thu phạt (YC08, QĐ5) ----------

func TestTC12Payment(t *testing.T) {
	f := setup(t)
	r := f.reader(t, "Độc giả")
	_, bc := f.book(t, "Go", 100000, 1)
	_, err := f.borrow(r, bc[0])
	must(t, err)
	clock = clock.AddDate(0, 0, 19) // trễ 5 ngày → nợ 5.000
	_, err = f.giveBack(bc[0], "normal", 0)
	must(t, err)

	_, err = f.fines.Collect(f.ctx, PaymentInput{ReaderID: r.ID, Amount: 6000}, f.librarianID)
	wantCode(t, err, "PAYMENT_EXCEEDS_DEBT")
	info, err := f.fines.Collect(f.ctx, PaymentInput{ReaderID: r.ID, Amount: 2000}, f.librarianID)
	must(t, err)
	if info.Debt != 3000 {
		t.Fatalf("còn nợ %d, muốn 3000", info.Debt)
	}
}

// ---------- Gia hạn (YC12) và quyền sở hữu (TC21) ----------

func TestTC13Renew(t *testing.T) {
	f := setup(t)
	a, b := f.reader(t, "A"), f.reader(t, "B")
	_, bc := f.book(t, "Go", 100000, 1)
	res, err := f.borrow(a, bc[0])
	must(t, err)
	item := res.Items[0].ItemID

	// Thẻ sách trên điện thoại cần thể loại (màu bìa); màn hình Cho mượn cần hạn trả trước khi lập phiếu
	own, err := f.me.Loans(f.ctx, a.UserID, "active")
	must(t, err)
	elig, err := f.loans.CheckCard(f.ctx, *a.CardNo)
	must(t, err)
	if len(own) != 1 || own[0].CategoryID == 0 || elig.DueDate != res.Items[0].DueDate {
		t.Fatalf("lượt mượn %+v, hạn trả dự kiến %s, muốn có thể loại và hạn %s", own, elig.DueDate, res.Items[0].DueDate)
	}

	_, err = f.me.Renew(f.ctx, b.UserID, item)
	wantCode(t, err, "LOAN_NOT_FOUND") // TC21: không gia hạn được sách của người khác

	out, err := f.me.Renew(f.ctx, a.UserID, item)
	must(t, err)
	if out.DueDate.String() != "2026-12-05" {
		t.Fatalf("hạn sau gia hạn = %s, muốn 2026-12-05", out.DueDate)
	}
	_, err = f.me.Renew(f.ctx, a.UserID, item)
	wantCode(t, err, "RENEW_NOT_ALLOWED")

	mine, err := f.me.Loans(f.ctx, b.UserID, "active")
	must(t, err)
	if len(mine) != 0 {
		t.Fatalf("độc giả B thấy %d lượt mượn của người khác", len(mine))
	}
}

// ---------- Đặt giữ (YC14) ----------

func TestReservationFlow(t *testing.T) {
	f := setup(t)
	a, b, c := f.reader(t, "A"), f.reader(t, "B"), f.reader(t, "C")
	bookID, bc := f.book(t, "Go", 100000, 1)

	_, err := f.me.Reserve(f.ctx, b.UserID, bookID)
	wantCode(t, err, "RESERVE_NOT_NEEDED") // còn sách thì không cần đặt

	res, err := f.borrow(a, bc[0])
	must(t, err)
	_, err = f.me.Reserve(f.ctx, a.UserID, bookID)
	wantCode(t, err, "ALREADY_BORROWED")
	rb, err := f.me.Reserve(f.ctx, b.UserID, bookID)
	must(t, err)
	if rb.Status != "waiting" || rb.Position != 1 {
		t.Fatalf("lượt đặt của B: %+v", rb)
	}
	_, err = f.me.Reserve(f.ctx, b.UserID, bookID)
	wantCode(t, err, "RESERVATION_EXISTS")
	rc, err := f.me.Reserve(f.ctx, c.UserID, bookID)
	must(t, err)
	if rc.Position != 2 {
		t.Fatalf("C phải xếp thứ 2, đang %d", rc.Position)
	}

	_, err = f.me.Renew(f.ctx, a.UserID, res.Items[0].ItemID)
	wantCode(t, err, "RENEW_NOT_ALLOWED") // có người chờ thì không gia hạn

	ret, err := f.giveBack(bc[0], "normal", 0)
	must(t, err)
	if ret.Items[0].HeldFor == nil || *ret.Items[0].HeldFor != "B" || f.copyStatus(t, bc[0]) != "reserved" {
		t.Fatalf("sau khi trả phải giữ cho B: %+v, %s", ret.Items[0], f.copyStatus(t, bc[0]))
	}
	_, err = f.borrow(c, bc[0])
	wantCode(t, err, "COPY_RESERVED")

	// B không đến lấy: quá 3 ngày giữ thì chuyển cho C
	clock = clock.AddDate(0, 0, 4)
	_, err = f.borrow(c, bc[0])
	must(t, err)
	list, err := f.me.Reservations(f.ctx, b.UserID)
	must(t, err)
	if list[0].Status != "expired" {
		t.Fatalf("lượt của B = %s, muốn expired", list[0].Status)
	}
	list, err = f.me.Reservations(f.ctx, c.UserID)
	must(t, err)
	if list[0].Status != "fulfilled" {
		t.Fatalf("lượt của C = %s, muốn fulfilled", list[0].Status)
	}
}

func TestCancelReadyReservationPassesCopyOn(t *testing.T) {
	f := setup(t)
	a, b, c := f.reader(t, "A"), f.reader(t, "B"), f.reader(t, "C")
	bookID, bc := f.book(t, "Go", 100000, 1)
	_, err := f.borrow(a, bc[0])
	must(t, err)
	rb, err := f.me.Reserve(f.ctx, b.UserID, bookID)
	must(t, err)
	_, err = f.me.Reserve(f.ctx, c.UserID, bookID)
	must(t, err)
	_, err = f.giveBack(bc[0], "normal", 0)
	must(t, err)

	must(t, f.me.CancelReservation(f.ctx, b.UserID, rb.ID))
	cp, err := f.loans.LookupCopy(f.ctx, bc[0])
	must(t, err)
	if cp.HeldFor == nil || *cp.HeldFor != "C" {
		t.Fatalf("hủy lượt của B thì giữ cho C, đang giữ cho %v", cp.HeldFor)
	}
	wantCode(t, f.me.CancelReservation(f.ctx, b.UserID, rb.ID), "RESERVATION_CLOSED")
}

// ---------- Quy định (YC10) ----------

func TestSettingsUpdate(t *testing.T) {
	f := setup(t)
	must(t, f.settings.Update(f.ctx, map[string]int{"max_loans": 2}))
	r := f.reader(t, "Độc giả")
	_, bc := f.book(t, "Go", 100000, 3)
	_, err := f.borrow(r, bc...)
	wantCode(t, err, "LOAN_LIMIT_EXCEEDED")
	wantCode(t, f.settings.Update(f.ctx, map[string]int{"reader_min_age": 60}), "SETTING_INVALID")
	wantCode(t, f.settings.Update(f.ctx, map[string]int{"khong_co": 1}), "BAD_REQUEST")
}

// ---------- Nhân viên, vai trò (YC11, YC15, QĐ7) ----------

func TestStaffAndRoles(t *testing.T) {
	f := setup(t)
	admin := &domain.User{Email: "admin@test.local", PasswordHash: "x", FullName: "Admin", IsActive: true}
	must(t, f.users.CreateWithRole(f.ctx, admin, domain.RoleAdmin))

	_, err := f.staff.Update(f.ctx, admin.ID, admin.ID, StaffUpdate{IsActive: new(bool)})
	wantCode(t, err, "SELF_LOCK")
	var libRole int64
	must(t, testDB.Raw("SELECT id FROM roles WHERE code = 'librarian'").Scan(&libRole).Error)
	_, err = f.staff.AssignRoles(f.ctx, admin.ID, admin.ID, []int64{libRole})
	wantCode(t, err, "LAST_ADMIN") // TC20

	created, err := f.staff.Create(f.ctx, admin.ID, StaffInput{Email: "nv@test.local", FullName: "Nhân viên"})
	must(t, err)
	if len(created.Staff.Roles) != 1 || created.Staff.Roles[0] != "librarian" {
		t.Fatalf("vai trò mặc định = %v", created.Staff.Roles)
	}

	var adminRole, readerRole int64
	must(t, testDB.Raw("SELECT id FROM roles WHERE code = 'admin'").Scan(&adminRole).Error)
	must(t, testDB.Raw("SELECT id FROM roles WHERE code = 'reader'").Scan(&readerRole).Error)
	_, err = f.staff.AssignRoles(f.ctx, admin.ID, created.Staff.ID, []int64{readerRole})
	wantCode(t, err, "INVALID_ROLE")

	_, err = f.roles.Save(f.ctx, admin.ID, adminRole, RoleInput{Name: "Admin", Permissions: []string{"report:view"}})
	wantCode(t, err, "SYSTEM_ROLE_LOCKED") // TC19
	wantCode(t, f.roles.Delete(f.ctx, libRole), "SYSTEM_ROLE_LOCKED")

	// TC17: vai trò thu ngân chỉ có quyền thu phạt
	cashier, err := f.roles.Save(f.ctx, admin.ID, 0, RoleInput{Code: "cashier", Name: "Thu ngân",
		Permissions: []string{"admin:access", "reader:read", "fine:collect"}})
	must(t, err)
	_, err = f.staff.AssignRoles(f.ctx, admin.ID, created.Staff.ID, []int64{cashier.ID})
	must(t, err)
	set, err := f.perms.ForUser(f.ctx, created.Staff.ID)
	must(t, err)
	if _, ok := set["fine:collect"]; !ok {
		t.Fatal("thu ngân phải có fine:collect")
	}
	if _, ok := set["loan:create"]; ok {
		t.Fatal("thu ngân không được có loan:create")
	}
	wantCode(t, f.roles.Delete(f.ctx, cashier.ID), "ROLE_IN_USE")

	// TC18: thu hồi quyền có hiệu lực ngay (cache bị xóa)
	_, err = f.roles.Save(f.ctx, admin.ID, cashier.ID, RoleInput{Name: "Thu ngân", Permissions: []string{"admin:access"}})
	must(t, err)
	set, err = f.perms.ForUser(f.ctx, created.Staff.ID)
	must(t, err)
	if _, ok := set["fine:collect"]; ok {
		t.Fatal("đã gỡ fine:collect nhưng cache vẫn còn")
	}

	// Người chỉ có user:manage không được đặt lại mật khẩu/khóa tài khoản quyền cao hơn mình
	hr, err := f.roles.Save(f.ctx, admin.ID, 0, RoleInput{Code: "hr", Name: "Nhân sự",
		Permissions: []string{"admin:access", "user:manage"}})
	must(t, err)
	hrUser, err := f.staff.Create(f.ctx, admin.ID, StaffInput{Email: "hr@test.local", FullName: "Nhân sự", RoleIDs: []int64{hr.ID}})
	must(t, err)
	_, err = f.staff.Update(f.ctx, hrUser.Staff.ID, admin.ID, StaffUpdate{ResetPassword: true})
	wantCode(t, err, "STAFF_OUTRANKS")
	// hr cũng không tạo được thủ thư (vai trò mặc định) rồi đăng nhập bằng mật khẩu tạm
	_, err = f.staff.Create(f.ctx, hrUser.Staff.ID, StaffInput{Email: "tt2@test.local", FullName: "Thủ thư 2"})
	wantCode(t, err, "STAFF_OUTRANKS")
	_, err = f.staff.Update(f.ctx, hrUser.Staff.ID, admin.ID, StaffUpdate{IsActive: new(bool)})
	wantCode(t, err, "STAFF_OUTRANKS")
	reset, err := f.staff.Update(f.ctx, hrUser.Staff.ID, created.Staff.ID, StaffUpdate{ResetPassword: true})
	must(t, err) // thu ngân giờ chỉ còn admin:access, nằm trong quyền của hr
	if reset.TempPassword == "" {
		t.Fatal("đặt lại mật khẩu phải trả mật khẩu tạm")
	}

	// role:manage không cấp được quyền mình không có, kể cả cho chính mình
	rm, err := f.roles.Save(f.ctx, admin.ID, 0, RoleInput{Code: "role_mgr", Name: "Quản lý vai trò",
		Permissions: []string{"admin:access", "role:manage"}})
	must(t, err)
	rmUser, err := f.staff.Create(f.ctx, admin.ID, StaffInput{Email: "rm@test.local", FullName: "QL vai trò", RoleIDs: []int64{rm.ID}})
	must(t, err)
	_, err = f.staff.AssignRoles(f.ctx, rmUser.Staff.ID, rmUser.Staff.ID, []int64{rm.ID, adminRole})
	wantCode(t, err, "STAFF_OUTRANKS")
	_, err = f.roles.Save(f.ctx, rmUser.Staff.ID, rm.ID, RoleInput{Name: "QL vai trò",
		Permissions: []string{"admin:access", "role:manage", "loan:create"}})
	wantCode(t, err, "ROLE_OUTRANKS")
	_, err = f.roles.Save(f.ctx, rmUser.Staff.ID, libRole, RoleInput{Name: "Thủ thư", Permissions: []string{"admin:access"}})
	wantCode(t, err, "ROLE_OUTRANKS") // librarian đang có quyền mà role_mgr không có
	_, err = f.staff.AssignRoles(f.ctx, rmUser.Staff.ID, created.Staff.ID, []int64{cashier.ID})
	must(t, err) // thu ngân chỉ còn admin:access, nằm trong quyền của role_mgr

	locked := false
	_, err = f.staff.Update(f.ctx, admin.ID, created.Staff.ID, StaffUpdate{IsActive: &locked})
	must(t, err)
	_, err = f.perms.ForUser(f.ctx, created.Staff.ID)
	wantCode(t, err, "UNAUTHENTICATED")
}

func TestReportsAndDashboard(t *testing.T) {
	f := setup(t)
	r := f.reader(t, "Độc giả")
	_, bc := f.book(t, "Go", 100000, 2)
	_, err := f.borrow(r, bc...)
	must(t, err)
	clock = clock.AddDate(0, 0, 16)
	_, err = f.giveBack(bc[0], "normal", 0)
	must(t, err)

	d, err := f.reports.Dashboard(f.ctx)
	must(t, err)
	if d.ActiveLoans != 1 || d.OverdueLoans != 1 || d.TotalDebt != 2000 {
		t.Fatalf("dashboard = %+v", d)
	}
	over, err := f.reports.Overdue(f.ctx)
	must(t, err)
	if len(over) != 1 || over[0].DaysLate != 2 {
		t.Fatalf("quá hạn = %+v", over)
	}
	debtors, err := f.reports.Debtors(f.ctx)
	must(t, err)
	if len(debtors) != 1 || debtors[0].Debt != 2000 {
		t.Fatalf("độc giả nợ = %+v", debtors)
	}
	today := domain.Today(clock)
	byCat, err := f.reports.LoansByCategory(f.ctx, today.AddDays(-30), today)
	must(t, err)
	if len(byCat) != 1 || byCat[0].Loans != 2 {
		t.Fatalf("theo thể loại = %+v", byCat)
	}
}

// Trang giới thiệu: số liệu, quy định lấy từ settings, số đầu sách theo thể loại; sách mới lên trước
func TestLibraryInfoAndNewestBooks(t *testing.T) {
	f := setup(t)
	f.book(t, "An", 50000, 2)
	f.book(t, "Bình", 60000, 1)
	other, err := f.catalog.SaveNamed(f.ctx, "categories", 0, NamedInput{Name: "Văn học"})
	must(t, err)

	info, err := f.catalog.LibraryInfo(f.ctx)
	must(t, err)
	if info.Stats.Titles != 2 || info.Stats.Copies != 3 || info.Stats.Available != 3 {
		t.Fatalf("stats = %+v", info.Stats)
	}
	if info.Rules.LoanDays != 14 || info.Rules.MaxLoans != 5 || info.Rules.FinePerDay != 1000 {
		t.Fatalf("rules = %+v", info.Rules)
	}
	titles := map[int64]int{}
	for _, c := range info.Categories {
		titles[c.ID] = c.Titles
	}
	if titles[f.categoryID] != 2 || titles[other.ID] != 0 {
		t.Fatalf("categories = %+v", info.Categories)
	}

	byName, err := f.catalog.SearchBooks(f.ctx, BookFilter{}, NewPage(1, 10))
	must(t, err)
	newest, err := f.catalog.SearchBooks(f.ctx, BookFilter{Newest: true}, NewPage(1, 10))
	must(t, err)
	if byName.Data[0].Title != "An" || newest.Data[0].Title != "Bình" {
		t.Fatalf("thứ tự: theo tên %q, mới nhất %q", byName.Data[0].Title, newest.Data[0].Title)
	}
}
