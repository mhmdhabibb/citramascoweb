package channel

import (
	"citramascoweb-backend/internal/dto"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type channelService struct {
	channelRepo ChannelRepository
}

// NewChannelService creates a new channelService backed by the provided ChannelRepository.
func NewChannelService(repo ChannelRepository) *channelService {
	return &channelService{channelRepo: repo}
}

// FindAll returns all channels from the repository.
func (s *channelService) FindAll() ([]Channel, error) {
	channels, err := s.channelRepo.FindAll()
	if err != nil {
		return nil, err
	}

	return channels, nil
}

// Find returns a paginated list of channels for page and the total count.
func (s *channelService) Find(page int) ([]Channel, int, error) {
	channels, total, err := s.channelRepo.Find(page)
	if err != nil {
		return nil, 0, err
	}
	return channels, total, nil
}

// FindById returns the channel matching id from the repository.
func (s *channelService) FindById(id string) (*Channel, error) {
	channel, err := s.channelRepo.FindById(id)
	if err != nil {
		return nil, err
	}
	return channel, nil
}

// FindByName returns the channel matching name from the repository.
func (s *channelService) FindByName(name string) (*Channel, error) {
	channel, err := s.channelRepo.FindByName(name)
	if err != nil {
		return nil, err
	}
	return channel, nil
}

// Create generates the next sequential channel code (e.g., C-1, C-2) based on the last
// created channel, assigns a UUID, and persists the new Channel.
func (s *channelService) Create(req *dto.CreateChannelRequest) error {
	now := time.Now()

	lastChannel, err := s.channelRepo.GetLastChannel()
	if err != nil {
		return err
	}

	code := "C-1"
	if lastChannel != nil {
		parts := strings.Split(lastChannel.Code, "-")
		if len(parts) > 1 {
			lastCodePart := parts[len(parts)-1]
			lastIndex, err := strconv.Atoi(lastCodePart)
			if err == nil {
				code = fmt.Sprintf("C-%d", lastIndex+1)
			}
		} else {
			code = "C-2"
		}
	}

	newChannel := &Channel{
		Id:        uuid.New().String(),
		Name:      req.Name,
		Code:      code,
		CreatedAt: now,
	}

	err = s.channelRepo.Create(newChannel)
	if err != nil {
		return err
	}

	return nil
}

// Update loads the channel by id, updates its name and updated_at timestamp, and persists it.
func (s *channelService) Update(id string, req *dto.UpdateChannelRequest) error {
	channel, err := s.channelRepo.FindById(id)
	if err != nil {
		return err
	}

	channel.Name = req.Name
	channel.UpdatedAt = time.Now()

	err = s.channelRepo.Update(channel, id)
	if err != nil {
		return err
	}

	return nil
}

// Delete deletes the channel identified by id.
func (s *channelService) Delete(id string) error {
	err := s.channelRepo.Delete(id)
	if err != nil {
		return err
	}
	return nil
}

// GetLastChannel returns the most recently created channel from the repository.
func (s *channelService) GetLastChannel() (*Channel, error) {
	channel, err := s.channelRepo.GetLastChannel()
	if err != nil {
		return nil, err
	}
	return channel, nil
}
