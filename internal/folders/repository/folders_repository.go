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

func (r *FolderRepository) FindByUserAndName(username, folderName string) (*models.Folder, error) {
	var folder models.Folder

	err := r.db.Raw(`
		SELECT 
			"Folder".id,
			"Folder".id_user,
			"Folder".name,
			"Folder".is_private,
			"Profile".login as username
		FROM "Folder"
		INNER JOIN "Profile" ON "Folder".id_user = "Profile".id
		WHERE "Profile".login = ? AND "Folder".name = ?
	`, username, folderName).Scan(&folder).Error

	if err != nil {
		return nil, err
	}
	return &folder, nil
}

func (r *FolderRepository) GetUserFolders(userID int) ([]models.Folder, error) {
	var folders []models.Folder

	err := r.db.Raw(`
		SELECT 
			"Folder".id,
			"Folder".id_user,
			"Folder".name,
			"Folder".is_private,
			"Profile".login as username
		FROM "Folder"
		INNER JOIN "Profile" ON "Folder".id_user = "Profile".id
		WHERE "Folder".id_user = ?
	`, userID).Scan(&folders).Error

	if err != nil {
		log.Printf("GetUserFolders ошибка: %v", err)
		return nil, err
	}

	log.Printf("GetUserFolders: userID=%d, folders count=%d", userID, len(folders))

	return folders, nil
}

func (r *FolderRepository) GetPublicFolderPosts(folderID int) ([]postsModels.Post, error) {
	var posts []postsModels.Post
	err := r.db.Table("\"Post\"").
		Select("\"Post\".id, \"Post\".id_user, \"Post\".guest_name, \"Post\".title, \"Post\".photo1_link, \"Post\".photo2_link, \"Post\".photo3_link, \"Post\".created_at, \"Post\".deleted_at, \"Post\".life_period, \"Post\".content, \"Post\".link, \"Post\".is_private, \"Profile\".name as author_name, \"Profile\".login as username").
		Joins("INNER JOIN \"Post_in_folder\" ON \"Post\".id = \"Post_in_folder\".id_post").
		Joins("LEFT JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Post_in_folder\".id_folder = ? AND \"Post\".deleted_at IS NULL AND \"Post\".is_private = ?", folderID, false).
		Order("\"Post\".created_at DESC").
		Find(&posts).Error
	return posts, err
}

func (r *FolderRepository) AddPostToFolder(folderID, postID int) error {
	postInFolder := models.PostInFolder{
		PostID:   postID,
		FolderID: folderID,
	}
	return r.db.Create(&postInFolder).Error
}

func (r *FolderRepository) RemovePostFromFolder(folderID, postID int) error {
	return r.db.Where("id_folder = ? AND id_post = ?", folderID, postID).
		Delete(&models.PostInFolder{}).Error
}

func (r *FolderRepository) GetFolderPosts(folderID int) ([]postsModels.Post, error) {
	var posts []postsModels.Post
	err := r.db.Table("\"Post\"").
		Select("\"Post\".id, \"Post\".id_user, \"Post\".guest_name, \"Post\".title, \"Post\".photo1_link, \"Post\".photo2_link, \"Post\".photo3_link, \"Post\".created_at, \"Post\".deleted_at, \"Post\".life_period, \"Post\".content, \"Post\".link, \"Post\".is_private, \"Profile\".name as author_name, \"Profile\".login as username").
		Joins("INNER JOIN \"Post_in_folder\" ON \"Post\".id = \"Post_in_folder\".id_post").
		Joins("LEFT JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Post_in_folder\".id_folder = ? AND \"Post\".deleted_at IS NULL", folderID).
		Order("\"Post\".created_at DESC").
		Find(&posts).Error
	return posts, err
}

func (r *FolderRepository) IsPostInFolder(folderID, postID int) (bool, error) {
	var count int64
	err := r.db.Model(&models.PostInFolder{}).
		Where("id_folder = ? AND id_post = ?", folderID, postID).
		Count(&count).Error
	return count > 0, err
}

func (r *FolderRepository) CheckFolderOwnership(folderID, userID int) (bool, error) {
	var folder models.Folder
	err := r.db.Where("id = ? AND id_user = ?", folderID, userID).First(&folder).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *FolderRepository) IsFolderNameUnique(userID int, folderName string, excludeFolderID int) (bool, error) {
	var count int64
	query := r.db.Model(&models.Folder{}).
		Where("id_user = ? AND name = ?", userID, folderName)

	if excludeFolderID > 0 {
		query = query.Where("id != ?", excludeFolderID)
	}

	err := query.Count(&count).Error
	return count == 0, err
}

func (r *FolderRepository) GetUserByID(userID int) (*User, error) {
	var user User
	err := r.db.Table("\"Profile\"").
		Select("id, login as username").
		Where("id = ?", userID).
		First(&user).Error
	return &user, err
}

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}