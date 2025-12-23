package product

import (
	"context"
	"log/slog"
)

type Service struct {
	repo *Repository
	log  *slog.Logger
}

func NewService(repo *Repository,
	log *slog.Logger,
) *Service {
	log = log.With("module", "product")
	return &Service{
		repo: repo,
		log:  log,
	}
}

func (s *Service) CreateProduct(ctx context.Context, req CreateProductRequest) (*Product, error) {
	p := Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		CreatedBy:   "SYSTEM",
	}

	err := s.repo.InsertProduct(ctx, &p)
	if err != nil {
		s.log.Error(
			"create product failed",
			"err", err,
			"action", "create_product",
			"product_name", p.Name,
			"price", p.Price,
		)
		return nil, err
	}
	return &p, nil
}

func (s *Service) UpdateProduct(ctx context.Context, req UpdateProductRequest) error {
	err := s.repo.UpdateProduct(ctx, req)
	if err != nil {
		s.log.Error(
			"update product failed",
			"action", "update_product",
			"product_id", req.ID,
			"err", err,
		)
		return err
	}

	return nil
}

func (s *Service) DeleteProduct(ctx context.Context, id int64) error {
	err := s.repo.DeleteProduct(ctx, id)
	if err != nil {
		s.log.Error(
			"delete product failed",
			"action", "delete_product",
			"product_id", id,
			"err", err,
		)
		return err
	}

	return nil
}

func (s *Service) ListProducts(
	ctx context.Context,
	page int,
	limit int,
	order string,
) ([]Product, int64, error) {

	offset := (page - 1) * limit

	products, err := s.repo.FindProducts(ctx, limit, offset, order)
	if err != nil {
		s.log.Error("find products failed", "err", err)
		return nil, 0, err
	}

	total, err := s.repo.CountProducts(ctx)
	if err != nil {
		s.log.Error("count products failed", "err", err)
		return nil, 0, err
	}

	return products, total, nil
}
