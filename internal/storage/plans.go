package storage

import (
	"fmt"
	"networkworkbench/internal/domain"
)

func (s *Store) SavePlan(plan domain.Plan, credential *domain.Credentials) error {
	if credential != nil {
		if plan.Kind != "change" || plan.Intent.SSH == nil || !domain.ValidID(plan.Intent.SSH.SecretRef) {
			return fmt.Errorf("开局计划与凭据引用不一致")
		}
		if err := domain.ValidateBootstrapCredentials(*credential, plan.Intent.SSH.Username); err != nil {
			return err
		}
	} else if plan.Intent.SSH != nil {
		return fmt.Errorf("开局计划缺少凭据")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var packer recordPacker
	if credential != nil {
		if err = s.putRecord(tx, "secret", plan.Intent.SSH.SecretRef, *credential, &packer); err != nil {
			return err
		}
	}
	if err = s.putRecord(tx, "plan", plan.ID, plan, &packer); err != nil {
		return err
	}
	return tx.Commit()
}
