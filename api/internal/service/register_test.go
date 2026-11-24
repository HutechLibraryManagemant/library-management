package service

import (
	"strings"
	"testing"
	"time"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// ---------- Độc giả tự đăng ký (YC17) ----------

func registerInput(email, password string, dob time.Time) RegisterInput {
	return RegisterInput{
		ReaderInput: ReaderInput{FullName: " Trần Thị B ", Email: email, DateOfBirth: domain.NewDate(dob)},
		Password:    password,
	}
}

func TestRegisterIssuesCardAndLogsIn(t *testing.T) {
	f := setup(t)
	r, err := f.readers.Register(f.ctx, registerInput("B@Test.local", "matkhau123", time.Date(2003, 3, 8, 0, 0, 0, 0, time.UTC)))
	must(t, err)
	if r.FullName != "Trần Thị B" || r.Email != "b@test.local" {
		t.Fatalf("hồ sơ = %q %q", r.FullName, r.Email)
	}
	if r.CardNo == nil || *r.CardStatus != "active" || r.CardExpiresAt.String() != "2027-05-14" {
		t.Fatalf("thẻ = %v %v %v, muốn thẻ hiệu lực tới 2027-05-14", r.CardNo, r.CardStatus, r.CardExpiresAt)
	}

	var issuedBy int64
	must(t, testDB.Raw("SELECT issued_by FROM library_cards WHERE id = ?", *r.CardID).Scan(&issuedBy).Error)
	if issuedBy != r.UserID {
		t.Fatalf("người cấp thẻ = %d, muốn chính tài khoản %d", issuedBy, r.UserID)
	}
	roles, err := f.users.RoleCodes(f.ctx, r.UserID)
	must(t, err)
	if len(roles) != 1 || roles[0] != domain.RoleReader {
		t.Fatalf("vai trò = %v, muốn [reader]", roles)
	}

	// đăng nhập bằng mật khẩu tự đặt, không bị bắt đổi mật khẩu
	_, u, err := NewAuthService(f.users, "secret", time.Hour).Login(f.ctx, "b@test.local", "matkhau123")
	must(t, err)
	if u.MustChangePassword {
		t.Fatal("tự đặt mật khẩu thì không phải đổi ở lần đăng nhập đầu")
	}

	// thẻ dùng được ngay để mượn
	_, bc := f.book(t, "Go", 100000, 1)
	_, err = f.borrow(r, bc[0])
	must(t, err)
}

func TestRegisterRules(t *testing.T) {
	f := setup(t)
	adult := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

	_, err := f.readers.Register(f.ctx, registerInput("ngan@test.local", "1234567", adult))
	wantCode(t, err, "PASSWORD_TOO_SHORT")
	_, err = f.readers.Register(f.ctx, registerInput("dai@test.local", strings.Repeat("a", 73), adult))
	wantCode(t, err, "PASSWORD_TOO_LONG")

	// QĐ1: 16 tuổi bị từ chối, không để lại tài khoản nào
	_, err = f.readers.Register(f.ctx, registerInput("kid@test.local", "matkhau123", time.Date(2009, 11, 15, 0, 0, 0, 0, time.UTC)))
	wantCode(t, err, "READER_AGE_INVALID")
	var users int64
	must(t, testDB.Raw("SELECT count(*) FROM users WHERE email = 'kid@test.local'").Scan(&users).Error)
	if users != 0 {
		t.Fatal("đăng ký bị từ chối mà vẫn tạo tài khoản")
	}

	_, err = f.readers.Register(f.ctx, registerInput("x@test.local", "matkhau123", adult))
	must(t, err)
	_, err = f.readers.Register(f.ctx, registerInput("X@test.local", "matkhau456", adult))
	wantCode(t, err, "EMAIL_TAKEN")
}
