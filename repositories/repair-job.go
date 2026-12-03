package repositories

import (
	"context"
	"errors"
	"fmt"
	commErr "service-book/common/errors"
	"service-book/constants"
	constErr "service-book/constants/errors"
	constRepairJobErr "service-book/constants/errors/repairJobErr"
	"service-book/domains/dto"
	models "service-book/domains/models/repair-job"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type RepairJobRepository struct {
	db *gorm.DB
}

type IRepairJobRepository interface {
	FindAllWithPagination(context.Context, *dto.RepairJobRequestParam) ([]models.RepairJob, int64, error)
	FindAllWithoutPagination(context.Context) ([]models.RepairJob, error)
	FindByUUID(context.Context, string) (*models.RepairJob, error)
	Create(context.Context, *models.RepairJob) (*models.RepairJob, error)
	Update(context.Context, string, *models.RepairJob) (*models.RepairJob, error)
	Delete(context.Context, string) error

	CreateImage(context.Context, *models.RepairJobImage) (*models.RepairJobImage, error)
	FindImageByUUID(context.Context, string) (*models.RepairJobImage, error)
	UpdateImages(context.Context, uint, []string) error
}

func NewRepairJobRepository(db *gorm.DB) IRepairJobRepository {
	return &RepairJobRepository{
		db: db,
	}
}

func (r *RepairJobRepository) FindAllWithPagination(
	ctx context.Context,
	param *dto.RepairJobRequestParam,
) (
	[]models.RepairJob,
	int64,
	error,
) {
	var (
		repairJobs []models.RepairJob
		sort       string
		total      int64
	)

	order := "desc"
	if param.SortOrder != nil && *param.SortOrder != "" {
		order = *param.SortOrder
	}

	if param.SortColumn != nil && *param.SortColumn != "" {
		sort = fmt.Sprintf("%s %s", *param.SortColumn, order)
	} else {
		sort = "received_at desc"
	}

	limit := param.Limit
	offset := (param.Page - 1) * limit
	err := r.db.
		WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order(sort).
		Find(&repairJobs).Error
	if err != nil {
		return nil, 0, commErr.WrapError(constErr.ErrSQLError)
	}

	err = r.db.
		WithContext(ctx).
		Model(&models.RepairJob{}).
		Count(&total).Error
	if err != nil {
		return nil, 0, commErr.WrapError(constErr.ErrSQLError)
	}

	return repairJobs, total, nil
}

func (r *RepairJobRepository) FindAllWithoutPagination(ctx context.Context) ([]models.RepairJob, error) {
	var repairJobs []models.RepairJob

	err := r.db.
		WithContext(ctx).
		Where("is_deleted = false").
		Find(&repairJobs).Error
	if err != nil {
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return repairJobs, nil
}

func (r *RepairJobRepository) FindByUUID(
	ctx context.Context,
	uuid string,
) (
	*models.RepairJob,
	error,
) {
	var repairJob models.RepairJob

	err := r.db.
		WithContext(ctx).
		Where("uuid = ?", uuid).
		First(&repairJob).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commErr.WrapError(constRepairJobErr.ErrRepairJobNotFound)
		}

		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &repairJob, nil
}

func (r *RepairJobRepository) Create(
	ctx context.Context,
	req *models.RepairJob,
) (
	*models.RepairJob,
	error,
) {
	repairJob := models.RepairJob{
		UUID:             uuid.New(),
		Status:           constants.StatusDiterima,
		NameClient:       req.NameClient,
		PhoneNumber:      req.PhoneNumber,
		ItemType:         req.ItemType,
		IssueDescription: req.IssueDescription,
		Images:           req.Images,
	}

	err := r.db.WithContext(ctx).Create(&repairJob).Error
	if err != nil {
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &repairJob, nil
}

func (r *RepairJobRepository) Update(ctx context.Context,
	uuid string,
	req *models.RepairJob,
) (*models.RepairJob, error) {
	repairJob := models.RepairJob{
		Status:           req.Status,
		NameClient:       req.NameClient,
		PhoneNumber:      req.PhoneNumber,
		ItemType:         req.ItemType,
		IssueDescription: req.IssueDescription,
		Images:           req.Images,
	}

	err := r.db.WithContext(ctx).Where("uuid = ?", uuid).Updates(&repairJob).Error
	if err != nil {
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &repairJob, nil
}

func (r *RepairJobRepository) Delete(ctx context.Context, uuid string) error {
	req := &models.RepairJob{}
	now := time.Now()
	err := r.db.WithContext(ctx).
		Model(req).
		Where("uuid = ?", uuid).
		Updates(map[string]interface{}{
			"isDeleted":  true,
			"deleted_at": now,
		}).
		Error

	if err != nil {
		return commErr.WrapError(constErr.ErrSQLError)
	}

	return nil
}

func (r *RepairJobRepository) CreateImage(
	ctx context.Context,
	img *models.RepairJobImage,
) (*models.RepairJobImage, error) {
	if img.UUID == uuid.Nil {
		img.UUID = uuid.New()
	}

	if err := r.db.WithContext(ctx).Create(img).Error; err != nil {
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return img, nil
}

func (r *RepairJobRepository) FindImageByUUID(
	ctx context.Context,
	imageUUID string,
) (*models.RepairJobImage, error) {
	var img models.RepairJobImage
	err := r.db.
		WithContext(ctx).
		Where("uuid = ?", imageUUID).
		First(&img).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commErr.WrapError(constRepairJobErr.ErrRepairJobNotFound)
		}
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &img, nil
}

func (r *RepairJobRepository) UpdateImages(
	ctx context.Context,
	id uint,
	images []string,
) error {
	err := r.db.WithContext(ctx).
		Model(&models.RepairJob{}).
		Where("id =?", id).
		Update("images", pq.StringArray(images)).Error

	if err != nil {
		return commErr.WrapError(constErr.ErrSQLError)
	}
	return nil

}
