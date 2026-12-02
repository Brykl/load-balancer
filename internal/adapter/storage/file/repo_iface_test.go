package file_test

import (
	"github.com/Brykl/load-balancer/internal/adapter/storage/file"
	"github.com/Brykl/load-balancer/internal/usecase/service"
)

var _ service.Repository = (*file.Repo)(nil)
