package domain

import (
	"fmt"
	"time"
)

// ResolveCoverageForProduct normalizes category-specific coverage inputs into a policy term.
//
//	func ResolveCoverageForProduct(productCategory string, ageAtEntry int, policyTerm *int, premiumCeasingAge *int) (int, *int, error) {
//		normalizedCategory := NormalizeProductCategory(productCategory)
// func ResolveCoverageForProduct(productCode string, ageAtEntry int, policyTerm *int, premiumCeasingAge *int) (int, *int, error) {
// 	switch {
// 	// case UsesPolicyTerm(normalizedCategory):
// 	case UsesPolicyTerm(productCode):
// 		if policyTerm == nil || *policyTerm <= 0 {
// 			return 0, nil, fmt.Errorf("policy_term is required for product category %s", productCode)
// 		}
// 		return *policyTerm, nil, nil

// 	case UsesPremiumCeasingAge(productCode):
// 		if premiumCeasingAge == nil || *premiumCeasingAge <= ageAtEntry {
// 			return 0, nil, fmt.Errorf("premium_ceasing_age is required and must be greater than age_at_entry for product category %s", productCode)
// 		}
// 		return *premiumCeasingAge - ageAtEntry, premiumCeasingAge, nil

// 	default:
// 		return 0, nil, fmt.Errorf("unsupported product category: %s", productCode)
// 	}
// }
func UsesPolicyTerm(productCode string) bool {
	switch productCode {
	case "1002", "1005", "5002", "5003":
		// func NormalizeProductCategory(productCategory string) string {
		// 	return strings.ToUpper(strings.TrimSpace(productCategory))
		// }

		// func UsesPolicyTerm(productCategory string) bool {
		// 	switch NormalizeProductCategory(productCategory) {
		// 	case string(ProductCategoryAEA), string(ProductCategoryJLA), string(ProductCategoryTenYear):
		return true
	default:
		return false
	}
}

func UsesPolicyCategory(productCategory string) bool {
	switch productCategory {
	case string(ProductCategoryAEA), string(ProductCategoryJLA):
		return true
	default:
		return false
	}
}


func UsesPremiumCeasingAge(productCode string) bool {
	switch productCode {
	case "1001", "1003", "1004", "1006", "5001", "5004", "5005", "5006":
		return true
	default:
		return false
	}
}

func ResolveAEAWithdrawalDates(policyTerm int, commencementDate time.Time) (*time.Time, *time.Time, *time.Time, error) {
	if commencementDate.IsZero() {
		return nil, nil, nil, fmt.Errorf("commencement date is required to calculate AEA withdrawal dates")
	}

	offsets, ok := map[int][3]int{
		15: {6, 9, 12},
		20: {8, 12, 16},
	}[policyTerm]
	if !ok {
		return nil, nil, nil, fmt.Errorf("unsupported AEA policy term: %d", policyTerm)
	}

	first := commencementDate.AddDate(offsets[0], 0, 0)
	second := commencementDate.AddDate(offsets[1], 0, 0)
	third := commencementDate.AddDate(offsets[2], 0, 0)

	return &first, &second, &third, nil
}
