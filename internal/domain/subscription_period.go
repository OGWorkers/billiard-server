package domain

import "fmt"

const SubscriptionDaysPerMonth = 30

func NormalizeSubscriptionPeriodMonths(months int) int {
	if months <= 0 {
		return 1
	}
	return months
}

func SubscriptionPeriodDays(months int) int {
	return NormalizeSubscriptionPeriodMonths(months) * SubscriptionDaysPerMonth
}

func FormatSubscriptionPeriodMonths(months int) string {
	months = NormalizeSubscriptionPeriodMonths(months)
	mod10 := months % 10
	mod100 := months % 100

	var word string
	switch {
	case mod100 >= 11 && mod100 <= 14:
		word = "месяцев"
	case mod10 == 1:
		word = "месяц"
	case mod10 >= 2 && mod10 <= 4:
		word = "месяца"
	default:
		word = "месяцев"
	}

	return fmt.Sprintf("%d %s", months, word)
}

func (s *SubscriptionPaymentSettings) NormalizedPeriodMonths() int {
	if s == nil {
		return 1
	}
	return NormalizeSubscriptionPeriodMonths(s.PeriodMonths)
}
