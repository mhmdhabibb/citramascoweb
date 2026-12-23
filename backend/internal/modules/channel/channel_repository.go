package channel

import "gorm.io/gorm"

type ChannelRepository interface {
	FindAll() ([]Channel, error)
	Find(page int) ([]Channel, int, error)
	Create(channel *Channel) error
	FindById(id string) (*Channel, error)
	FindByName(name string) (*Channel, error)
	Update(channel *Channel, id string) error
	Delete(id string) error
	GetLastChannel() (*Channel, error)
}

type channelRepo struct {
	db *gorm.DB
}

// NewChannelRepository creates a new ChannelRepository backed by the given GORM database.
func NewChannelRepository(db *gorm.DB) ChannelRepository {
	return &channelRepo{db: db}
}

// FindAll returns all channels from the database.
func (r *channelRepo) FindAll() ([]Channel, error) {
	var channels []Channel

	err := r.db.Find(&channels).Error
	if err != nil {
		return nil, err
	}

	return channels, nil
}

// Find returns up to 10 channels for the given 1-based page along with the total record count.
func (r *channelRepo) Find(page int) ([]Channel, int, error) {
	var channels []Channel
	limit := 10
	offset := (page - 1) * limit
	var total int64

	err := r.db.Model(&Channel{}).Count(&total).Error

	if err != nil {
		return nil, 0, err
	}

	err = r.db.Limit(limit).Offset(offset).Find(&channels).Error
	if err != nil {
		return nil, 0, err
	}

	return channels, int(total), nil
}

// FindById returns the channel matching id, or (nil, nil) if no record exists.
func (r *channelRepo) FindById(id string) (*Channel, error) {
	var channel Channel

	err := r.db.First(&channel, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return &channel, nil
}

// Create inserts a new Channel record into the database.
func (r *channelRepo) Create(channel *Channel) error {
	err := r.db.Create(&channel).Error

	if err != nil {
		return err
	}

	return nil
}

// FindByName returns the channel matching name, or (nil, nil) if no record exists.
func (r *channelRepo) FindByName(name string) (*Channel, error) {
	var channel Channel

	err := r.db.Where("name = ?", name).First(&channel).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return &channel, nil
}

// Update applies non-zero fields of channel to the record matching id.
func (r *channelRepo) Update(channel *Channel, id string) error {
	err := r.db.Model(&Channel{}).Where("id = ?", id).Updates(channel).Error

	if err != nil {
		return err
	}

	return nil
}

// Delete deletes the channel record matching id.
func (r *channelRepo) Delete(id string) error {
	err := r.db.Delete(&Channel{}, "id = ?", id).Error
	if err != nil {
		return err
	}
	return nil
}

// GetLastChannel returns the most recently created channel ordered by created_at desc,
// or (nil, nil) if no record exists.
func (r *channelRepo) GetLastChannel() (*Channel, error) {
	var channel Channel
	err := r.db.Order("created_at desc").First(&channel).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &channel, nil
}
