package member

import (
	"citramascoweb-backend/internal/modules/crm/guest"
	"citramascoweb-backend/internal/modules/rooms/reservation"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists        = errors.New("email is already registered as a member")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountInactive    = errors.New("member account is not active")
)

type MemberService interface {
	Register(req *RegisterMemberRequest) (*MemberAuthResponse, error)
	Login(req *LoginMemberRequest) (*MemberAuthResponse, error)
	GetProfile(memberId string) (*Member, error)
	UpdateProfile(memberId string, req *UpdateMemberProfileRequest) (*Member, error)
	GetStays(memberId string) ([]reservation.Reservation, error)
	ListAll() ([]Member, error)
}

type memberService struct {
	repo MemberRepository
}

func NewMemberService(repo MemberRepository) MemberService {
	return &memberService{repo: repo}
}

func generateMemberCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return fmt.Sprintf("CML-%d", time.Now().Unix()%900000+100000)
	}
	return fmt.Sprintf("CML-%06d", n.Int64()+100000)
}

func splitFullName(fullName string) (first, last string) {
	parts := strings.Fields(strings.TrimSpace(fullName))
	if len(parts) == 0 {
		return "", ""
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], strings.Join(parts[1:], " ")
}

func (s *memberService) Register(req *RegisterMemberRequest) (*MemberAuthResponse, error) {
	fullName := strings.TrimSpace(req.FullName)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	phone := strings.TrimSpace(req.Phone)

	if fullName == "" {
		return nil, errors.New("full_name is required")
	}
	if email == "" {
		return nil, errors.New("email is required")
	}
	if len(req.Password) < 6 {
		return nil, errors.New("password must be at least 6 characters")
	}

	existing, err := s.repo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrEmailExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	var guestId *string
	if existingGuest, err := s.repo.FindGuestByEmail(email); err == nil && existingGuest != nil {
		id := existingGuest.Id
		guestId = &id
	} else {
		first, last := splitFullName(fullName)
		newGuest := &guest.Guest{
			Id:        uuid.NewString(),
			FirstName: first,
			LastName:  last,
			Email:     email,
			Phone:     phone,
			GuestType: "regular",
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := s.repo.CreateGuest(newGuest); err != nil {
			return nil, err
		}
		id := newGuest.Id
		guestId = &id
	}

	m := &Member{
		Id:           uuid.NewString(),
		MemberCode:   generateMemberCode(),
		GuestId:      guestId,
		FullName:     fullName,
		Email:        email,
		Phone:        phone,
		PasswordHash: string(hash),
		Tier:         MemberTierDefault,
		Status:       MemberStatusActive,
		LastLoginAt:  &now,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.Create(m); err != nil {
		return nil, err
	}

	token, err := GenerateMemberToken(m)
	if err != nil {
		return nil, err
	}
	return &MemberAuthResponse{
		Token:  token,
		Member: m,
	}, nil
}

func (s *memberService) Login(req *LoginMemberRequest) (*MemberAuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || req.Password == "" {
		return nil, ErrInvalidCredentials
	}

	m, err := s.repo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, ErrInvalidCredentials
	}
	if m.Status != MemberStatusActive {
		return nil, ErrAccountInactive
	}
	if err := bcrypt.CompareHashAndPassword([]byte(m.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	now := time.Now()
	_ = s.repo.UpdateLastLogin(m.Id, now)
	m.LastLoginAt = &now

	token, err := GenerateMemberToken(m)
	if err != nil {
		return nil, err
	}
	return &MemberAuthResponse{
		Token:  token,
		Member: m,
	}, nil
}

func (s *memberService) GetProfile(memberId string) (*Member, error) {
	return s.repo.FindById(memberId)
}

func (s *memberService) UpdateProfile(memberId string, req *UpdateMemberProfileRequest) (*Member, error) {
	fullName := strings.TrimSpace(req.FullName)
	phone := strings.TrimSpace(req.Phone)
	if fullName == "" && phone == "" {
		return nil, errors.New("at least one of full_name or phone is required")
	}
	if err := s.repo.UpdateProfile(memberId, fullName, phone); err != nil {
		return nil, err
	}
	return s.repo.FindById(memberId)
}

func (s *memberService) GetStays(memberId string) ([]reservation.Reservation, error) {
	m, err := s.repo.FindById(memberId)
	if err != nil {
		return nil, err
	}
	return s.repo.FindStays(m.Id, m.GuestId, m.Email)
}

func (s *memberService) ListAll() ([]Member, error) {
	return s.repo.FindAll()
}
