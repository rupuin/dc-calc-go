package discount

type Discount interface {
	IsApplicable(carrier, pkgSize string, month int) bool
}

type LowestSmallShipment struct {
	PackageSize string
}

func NewLowestSmallShipment(pkgSize string) *LowestSmallShipment {
	return &LowestSmallShipment{
		PackageSize: pkgSize,
	}
}

func (lss *LowestSmallShipment) IsApplicable(_ string, pkgSize string, _ int) bool {
	return lss.PackageSize == pkgSize
}

type MonthlyCarrier struct {
	Carrier      string
	PackageSize  string
	Frequency    int
	TimesApplied int
	MonthApplied int
}

func NewMonthlyCarrier(carrier, pkgSize string, freq int) *MonthlyCarrier {
	return &MonthlyCarrier{
		Carrier:      carrier,
		PackageSize:  pkgSize,
		Frequency:    freq,
		TimesApplied: 0,
		MonthApplied: 0,
	}
}

func (mc *MonthlyCarrier) IsApplicable(carrier, pkgSize string, month int) bool {
	if mc.Carrier == carrier && mc.PackageSize == pkgSize {
		mc.TimesApplied += 1
		if mc.TimesApplied%mc.Frequency == 0 && mc.MonthApplied != month {
			mc.MonthApplied = month
			return true
		}
	}
	return false
}
