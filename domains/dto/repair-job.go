package dto

import (
	"mime/multipart"
	"service-book/constants"
	itemlist "service-book/constants/item-list"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RepairJobRequest struct {
	NameClient       string                 `form:"nameClient" validate:"required"`
	PhoneNumber      string                 `form:"phoneNumber" validate:"required"`
	ItemType         itemlist.ItemType      `form:"itemType" validate:"required"`
	IssueDescription string                 `form:"issueDescription" validate:"required"`
	Images           []multipart.FileHeader `form:"images"`
}

type UpdateRepairJobRequest struct {
	UUID             string                 `form:"uuid"`
	Status           constants.Status       `form:"status" validate:"required,oneof=DITERIMA DIKERJAKAN SELESAI BATAL"`
	NameClient       string                 `form:"nameClient"`
	PhoneNumber      string                 `form:"phoneNumber"`
	ItemType         itemlist.ItemType      `form:"itemType"`
	IssueDescription string                 `form:"issueDescription"`
	Images           []multipart.FileHeader `form:"images"`
}

type RepairJobResponse struct {
	UUID             uuid.UUID         `json:"uuid"`
	NameClient       string            `json:"nameClient"`
	Status           constants.Status  `json:"status"`
	PhoneNumber      string            `json:"phoneNumber"`
	ItemType         itemlist.ItemType `json:"itemType"`
	IssueDescription string            `json:"issueDescription"`
	Images           []string          `json:"images"`
	ReceivedAt       *time.Time        `json:"received_at"`
	UpdatedAt        *time.Time        `json:"updated_at"`
	DeletedAt        *gorm.DeletedAt   `json:"deleted_at"`
	IsDeleted        bool              `json:"is_deleted"`
}

type RepairJobDetailResponse struct {
	NameClient       string            `json:"nameClient"`
	Status           constants.Status  `json:"status"`
	PhoneNumber      string            `json:"phoneNumber"`
	ItemType         itemlist.ItemType `json:"itemType"`
	IssueDescription string            `json:"issueDescription"`
	Images           []string          `json:"images"`
	ReceivedAt       *time.Time        `json:"receivedAt"`
	UpdatedAt        *time.Time        `json:"updatedAt"`
	DeletedAt        *time.Time        `json:"deletedAt"`
	IsDeleted        bool              `json:"isDeleted"`
}

//Pagination

type RepairJobRequestParam struct {
	Page       int     `form:"page" validate:"required"`
	Limit      int     `form:"limit" validate:"required"`
	SortColumn *string `form:"sortColumn"`
	SortOrder  *string `form:"sortOrder"`
}
