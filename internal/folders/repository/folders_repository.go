package repository

import (
	"log"
	"shareinfo/internal/folders/models"
	postsModels "shareinfo/internal/posts/models"

	"gorm.io/gorm"
)

type FolderRepository struct {
	db *gorm.DB
}

func NewFolderRepository(db *gorm.DB) *FolderRepository {
	return &FolderRepository{db: db}
}

func (r *FolderRepository) Create(folder *models.Folder) error {
	return r.db.Create(folder).Error
}

func (r *FolderRepository) Update(folder *models.Folder) error {
	return r.db.Save(folder).Error
}

func (r *FolderRepository) UpdateFields(folderID int, updates map[string]interface{}) error {
	return r.db.Model(&models.Folder{}).Where("id = ?", folderID).Updates(updates).Error
}

func (r *FolderRepository) Delete(folder *models.Folder) error {
	if err := r.db.Where("id_folder = ?", folder.ID).Delete(&models.PostInFolder{}).Error; err != nil {
		return err
	}
	return r.db.Delete(folder).Error
}

func (r *FolderRepository) FindByID(id int) (*models.Folder, error) {
	var folder models.Folder
	err := r.db.Where("id = ?", id).First(&folder).Error
	if err != nil {
		return nil, err
	}
	return &folder, nil
}

