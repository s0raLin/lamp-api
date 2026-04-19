package service

import (
	"lamp-api/db"
	"lamp-api/model"
)

type LampService struct{}

func NewLampService() *LampService {
	return &LampService{}
}

func (s *LampService) Add(lamp *model.Lamp) error {
	return db.DB.Create(lamp).Error
}

func (s *LampService) GetById(id string) (*model.Lamp, error) {
	var lamp model.Lamp
	err := db.DB.First(&lamp, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &lamp, nil
}

func (s *LampService) List() ([]model.Lamp, error) {
	var lamps []model.Lamp
	err := db.DB.Find(&lamps).Error
	return lamps, err
}

func (s *LampService) Search(brand string) ([]model.Lamp, error) {
	var lamps []model.Lamp
	err := db.DB.Where("brand LIKE ?", "%"+brand+"%").Find(&lamps).Error
	return lamps, err
}

func (s *LampService) Update(id string, lamp *model.Lamp) error {
	return db.DB.Model(&model.Lamp{}).Where("id = ?", id).Updates(lamp).Error
}

func (s *LampService) Delete(id string) error {
	return db.DB.Where("id = ?", id).Delete(&model.Lamp{}).Error
}
