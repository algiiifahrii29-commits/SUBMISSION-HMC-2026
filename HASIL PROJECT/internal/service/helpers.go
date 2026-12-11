package service

import "taskflow-api/internal/domain"

// canAccessResource mengecek apakah user adalah pemilik resource atau seorang admin.
func canAccessResource(actorID int64, actorRole string, ownerID int64) bool {
	return actorRole == domain.RoleAdmin || actorID == ownerID
}
