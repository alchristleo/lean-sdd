package stockroom

import (
	"fmt"
	"regexp"
	"strings"
)

var codeRE = regexp.MustCompile(`^[A-Z][A-Z0-9-]{1,15}$`)

func validateWarehouse(w Warehouse) error {
	if !codeRE.MatchString(w.Code) {
		return fmt.Errorf("%w: warehouse code must match %s", ErrInvalid, codeRE)
	}
	if strings.TrimSpace(w.Name) == "" {
		return fmt.Errorf("%w: warehouse name is required", ErrInvalid)
	}
	if w.Capacity < 1 {
		return fmt.Errorf("%w: warehouse capacity must be positive", ErrInvalid)
	}
	return nil
}

func validateItem(it Item) error {
	if strings.TrimSpace(it.ID) == "" {
		return fmt.Errorf("%w: item id is required", ErrInvalid)
	}
	if strings.TrimSpace(it.Name) == "" {
		return fmt.Errorf("%w: item name is required", ErrInvalid)
	}
	if it.Warehouse == "" {
		return fmt.Errorf("%w: item warehouse is required", ErrInvalid)
	}
	if it.Qty < 0 {
		return fmt.Errorf("%w: item qty must not be negative", ErrInvalid)
	}
	return nil
}
