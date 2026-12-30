package lost_and_found

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

type Repository interface {
	List(filter ReportFilter) ([]LostAndFoundReport, int64, error)
	GetById(id string) (*LostAndFoundReport, error)
	GetByReportNo(reportNo string) (*LostAndFoundReport, error)
	CountByDate(foundDate string) (int64, error)
	GetSummary(todayISO string) (Summary, error)
	FindOwner(guestId, memberId *string) (*OwnerOption, error)
	SearchOwners(search string, limit int) ([]OwnerOption, error)
	Create(report *LostAndFoundReport) error
	Update(report *LostAndFoundReport) error
	Delete(id string) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) List(filter ReportFilter) ([]LostAndFoundReport, int64, error) {
	q := r.db.Model(&LostAndFoundReport{})

	if st := strings.ToLower(strings.TrimSpace(filter.Status)); st != "" && st != "all" {
		q = q.Where("LOWER(status) = ?", st)
	}
	if rm := strings.TrimSpace(filter.RoomNumber); rm != "" {
		q = q.Where("room_number = ?", rm)
	}
	if d := strings.TrimSpace(filter.Date); d != "" {
		q = q.Where("found_date = ?", d)
	}
	if s := strings.TrimSpace(filter.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where(
			"LOWER(report_no) LIKE ? OR LOWER(item_name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(location_found) LIKE ? OR LOWER(room_number) LIKE ? OR LOWER(found_by) LIKE ? OR LOWER(received_by_supervisor) LIKE ? OR LOWER(owner_name) LIKE ? OR LOWER(owner_phone) LIKE ? OR LOWER(email_sent_to) LIKE ?",
			like, like, like, like, like, like, like, like, like, like,
		)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := (page - 1) * limit

	var items []LostAndFoundReport
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *repository) GetById(id string) (*LostAndFoundReport, error) {
	var report LostAndFoundReport
	if err := r.db.Where("id = ?", id).First(&report).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("lost & found report not found")
		}
		return nil, err
	}
	return &report, nil
}

func (r *repository) GetByReportNo(reportNo string) (*LostAndFoundReport, error) {
	var report LostAndFoundReport
	if err := r.db.Where("report_no = ?", strings.TrimSpace(reportNo)).First(&report).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("lost & found report not found")
		}
		return nil, err
	}
	return &report, nil
}

func (r *repository) CountByDate(foundDate string) (int64, error) {
	var count int64
	err := r.db.Unscoped().Model(&LostAndFoundReport{}).
		Where("found_date = ?", strings.TrimSpace(foundDate)).
		Count(&count).Error
	return count, err
}

func (r *repository) GetSummary(todayISO string) (Summary, error) {
	var list []LostAndFoundReport
	if err := r.db.Select("id", "status", "found_date", "created_at").Find(&list).Error; err != nil {
		return Summary{}, err
	}
	var sum Summary
	sum.Total = len(list)
	for _, it := range list {
		if it.Status == StatusReturned {
			sum.Returned++
		} else {
			sum.Stored++
		}
		if it.FoundDate == todayISO || it.CreatedAt.Format("2006-01-02") == todayISO {
			sum.LoggedToday++
		}
	}
	return sum, nil
}

func formatGuestFullName(first, last string) string {
	return strings.TrimSpace(strings.TrimSpace(first) + " " + strings.TrimSpace(last))
}

func formatGuestAddress(address, city, postalCode string) string {
	parts := make([]string, 0, 3)
	for _, p := range []string{address, city, postalCode} {
		if t := strings.TrimSpace(p); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, ", ")
}

type guestRow struct {
	Id         string
	FirstName  string
	LastName   string
	Email      string
	Phone      string
	Address    string
	City       string
	PostalCode string
}

type memberRow struct {
	Id         string
	MemberCode string
	GuestId    *string
	FullName   string
	Email      string
	Phone      string
}

func (r *repository) FindOwner(guestId, memberId *string) (*OwnerOption, error) {
	mid := ""
	if memberId != nil {
		mid = strings.TrimSpace(*memberId)
	}
	gid := ""
	if guestId != nil {
		gid = strings.TrimSpace(*guestId)
	}
	if mid == "" && gid == "" {
		return nil, nil
	}

	var opt OwnerOption
	var linkedGuestId string

	if mid != "" {
		var m memberRow
		err := r.db.Table("members").
			Select("id, member_code, guest_id, full_name, email, phone").
			Where("id = ? AND deleted_at IS NULL", mid).
			First(&m).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("member not found")
			}
			return nil, err
		}
		mID := m.Id
		opt.Source = "member"
		opt.MemberId = &mID
		opt.MemberCode = m.MemberCode
		opt.Name = strings.TrimSpace(m.FullName)
		opt.Email = strings.TrimSpace(m.Email)
		opt.Phone = strings.TrimSpace(m.Phone)
		if m.GuestId != nil && strings.TrimSpace(*m.GuestId) != "" {
			linkedGuestId = strings.TrimSpace(*m.GuestId)
		}
	}

	targetGuestId := gid
	if targetGuestId == "" {
		targetGuestId = linkedGuestId
	}

	if targetGuestId != "" {
		var g guestRow
		err := r.db.Table("guests").
			Select("id, first_name, last_name, email, phone, address, city, postal_code").
			Where("id = ? AND deleted_at IS NULL", targetGuestId).
			First(&g).Error
		if err != nil {
			if gid != "" {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, errors.New("guest not found")
				}
				return nil, err
			}
		} else {
			gID := g.Id
			opt.GuestId = &gID
			if opt.Source == "" {
				opt.Source = "guest"
			}
			if opt.Name == "" {
				opt.Name = formatGuestFullName(g.FirstName, g.LastName)
			}
			if opt.Email == "" {
				opt.Email = strings.TrimSpace(g.Email)
			}
			if opt.Phone == "" {
				opt.Phone = strings.TrimSpace(g.Phone)
			}
			opt.Address = formatGuestAddress(g.Address, g.City, g.PostalCode)
		}
	}

	// If looked up by guest_id alone, attach linked member_id if one exists.
	if opt.MemberId == nil && opt.GuestId != nil {
		var m memberRow
		if err := r.db.Table("members").
			Select("id, member_code").
			Where("guest_id = ? AND deleted_at IS NULL", *opt.GuestId).
			First(&m).Error; err == nil && m.Id != "" {
			mID := m.Id
			opt.MemberId = &mID
			opt.MemberCode = m.MemberCode
			opt.Source = "member"
		}
	}

	return &opt, nil
}

func (r *repository) SearchOwners(search string, limit int) ([]OwnerOption, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	q := strings.ToLower(strings.TrimSpace(search))
	like := "%" + q + "%"

	results := make([]OwnerOption, 0)
	seenGuestIds := make(map[string]bool)

	// 1. Search members first
	var members []memberRow
	mq := r.db.Table("members").
		Select("id, member_code, guest_id, full_name, email, phone").
		Where("deleted_at IS NULL")
	if q != "" {
		mq = mq.Where(
			"LOWER(full_name) LIKE ? OR LOWER(email) LIKE ? OR LOWER(phone) LIKE ? OR LOWER(member_code) LIKE ?",
			like, like, like, like,
		)
	}
	if err := mq.Order("full_name ASC").Limit(limit).Find(&members).Error; err != nil {
		return nil, err
	}
	for _, m := range members {
		mID := m.Id
		opt := OwnerOption{
			Source:     "member",
			MemberId:   &mID,
			MemberCode: m.MemberCode,
			Name:       strings.TrimSpace(m.FullName),
			Email:      strings.TrimSpace(m.Email),
			Phone:      strings.TrimSpace(m.Phone),
		}
		if m.GuestId != nil && strings.TrimSpace(*m.GuestId) != "" {
			gID := strings.TrimSpace(*m.GuestId)
			opt.GuestId = &gID
			seenGuestIds[gID] = true
			var g guestRow
			if err := r.db.Table("guests").
				Select("id, first_name, last_name, email, phone, address, city, postal_code").
				Where("id = ? AND deleted_at IS NULL", gID).
				First(&g).Error; err == nil {
				if opt.Phone == "" {
					opt.Phone = strings.TrimSpace(g.Phone)
				}
				opt.Address = formatGuestAddress(g.Address, g.City, g.PostalCode)
			}
		}
		results = append(results, opt)
	}

	// 2. Search guests (excluding those already included via member)
	remaining := limit - len(results)
	if remaining > 0 {
		var guests []guestRow
		gq := r.db.Table("guests").
			Select("id, first_name, last_name, email, phone, address, city, postal_code").
			Where("deleted_at IS NULL")
		if q != "" {
			gq = gq.Where(
				"LOWER(first_name) LIKE ? OR LOWER(last_name) LIKE ? OR LOWER(CONCAT(first_name, ' ', last_name)) LIKE ? OR LOWER(email) LIKE ? OR LOWER(phone) LIKE ?",
				like, like, like, like, like,
			)
		}
		if err := gq.Order("first_name ASC, last_name ASC").Limit(limit).Find(&guests).Error; err != nil {
			return nil, err
		}
		for _, g := range guests {
			if seenGuestIds[g.Id] {
				continue
			}
			gID := g.Id
			results = append(results, OwnerOption{
				Source:  "guest",
				GuestId: &gID,
				Name:    formatGuestFullName(g.FirstName, g.LastName),
				Email:   strings.TrimSpace(g.Email),
				Phone:   strings.TrimSpace(g.Phone),
				Address: formatGuestAddress(g.Address, g.City, g.PostalCode),
			})
			if len(results) >= limit {
				break
			}
		}
	}

	return results, nil
}

func (r *repository) Create(report *LostAndFoundReport) error {
	return r.db.Create(report).Error
}

func (r *repository) Update(report *LostAndFoundReport) error {
	return r.db.Save(report).Error
}

func (r *repository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&LostAndFoundReport{}).Error
}
