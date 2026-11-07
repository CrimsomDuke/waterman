package enums

// Water Body Category Enums
type WaterBodyType string

const (
	TypeRiver   WaterBodyType = "RIVER"   // Río
	TypeStream  WaterBodyType = "STREAM"  // Arroyo
	TypeLake    WaterBodyType = "LAKE"    // Lago
	TypeWetland WaterBodyType = "WETLAND" // Humedal
)
