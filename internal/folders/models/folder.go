package models

type Folder struct {
	ID        int    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID    int    `gorm:"column:id_user;not null" json:"user_id"`
	Name      string `gorm:"column:name;not null;default:'Новая папка'" json:"name"`
	IsPrivate bool   `gorm:"column:is_private;not null;default:false" json:"is_private"`

	Username string `gorm:"->;column:username" json:"username,omitempty"`
}

func (Folder) TableName() string {
	return "Folder"
}

type PostInFolder struct {
	PostID   int `gorm:"column:id_post;primaryKey" json:"post_id"`
	FolderID int `gorm:"column:id_folder;primaryKey" json:"folder_id"`
}

func (PostInFolder) TableName() string {
	return "Post_in_folder"
}

type CreateFolderInput struct {
	Name      string `json:"name" binding:"required"`
	IsPrivate bool   `json:"is_private"`
}

type UpdateFolderInput struct {
	Name      string `json:"name"`
	IsPrivate *bool  `json:"is_private"`
}
