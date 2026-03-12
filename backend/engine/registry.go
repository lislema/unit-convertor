package engine

type Unit struct {
	Name   string
	Factor float64
	Dim    Dimension
}

var Units = map[string]Unit{

	// LENGTH
	"meter":     {"meter", 1, Dimension{1, 0, 0, 0, 0}},
	"kilometer": {"kilometer", 1000, Dimension{1, 0, 0, 0, 0}},
	"mile":      {"mile", 1609.344, Dimension{1, 0, 0, 0, 0}},
	"foot":      {"foot", 0.3048, Dimension{1, 0, 0, 0, 0}},
	"inch":      {"inch", 0.0254, Dimension{1, 0, 0, 0, 0}},

	// SUB-METER LENGTH
	"decimeter":  {"decimeter", 0.1, Dimension{1, 0, 0, 0, 0}},
	"centimeter": {"centimeter", 0.01, Dimension{1, 0, 0, 0, 0}},
	"millimeter": {"millimeter", 0.001, Dimension{1, 0, 0, 0, 0}},
	"micrometer": {"micrometer", 0.000001, Dimension{1, 0, 0, 0, 0}},
	"nanometer":  {"nanometer", 0.000000001, Dimension{1, 0, 0, 0, 0}},
	"picometer":  {"picometer", 1e-12, Dimension{1, 0, 0, 0, 0}},
	"femtometer": {"femtometer", 1e-15, Dimension{1, 0, 0, 0, 0}},
	"attometer":  {"attometer", 1e-18, Dimension{1, 0, 0, 0, 0}},

	// ASTRONOMICAL LENGTH
	"astronomical_unit": {"astronomical_unit", 149597870700, Dimension{1, 0, 0, 0, 0}},
	"lightyear":         {"lightyear", 9460700000000000, Dimension{1, 0, 0, 0, 0}},
	"parsec":            {"parsec", 30856775810000000, Dimension{1, 0, 0, 0, 0}},
	"kiloparsec":        {"kiloparsec", 3.085677581e19, Dimension{1, 0, 0, 0, 0}},
	"megaparsec":        {"megaparsec", 3.085677581e22, Dimension{1, 0, 0, 0, 0}},
	"gigaparsec":        {"gigaparsec", 3.085677581e25, Dimension{1, 0, 0, 0, 0}},

	// BIBLICAL LENGTH
	"cubit":       {"cubit", 0.4572, Dimension{1, 0, 0, 0, 0}},
	"span":        {"span", 0.2286, Dimension{1, 0, 0, 0, 0}},
	"handbreadth": {"handbreadth", 0.0762, Dimension{1, 0, 0, 0, 0}},
	"finger":      {"finger", 0.01905, Dimension{1, 0, 0, 0, 0}},
	"reed":        {"reed", 2.7432, Dimension{1, 0, 0, 0, 0}},
	"stadion":     {"stadion", 185, Dimension{1, 0, 0, 0, 0}},

	// MASS
	"kilogram": {"kilogram", 1, Dimension{0, 1, 0, 0, 0}},
	"gram":     {"gram", 0.001, Dimension{0, 1, 0, 0, 0}},
	"pound":    {"pound", 0.45359237, Dimension{0, 1, 0, 0, 0}},

	// SUB-KILOGRAM MASS
	"milligram": {"milligram", 1e-6, Dimension{0, 1, 0, 0, 0}},
	"microgram": {"microgram", 1e-9, Dimension{0, 1, 0, 0, 0}},
	"nanogram":  {"nanogram", 1e-12, Dimension{0, 1, 0, 0, 0}},
	"picogram":  {"picogram", 1e-15, Dimension{0, 1, 0, 0, 0}},
	"femtogram": {"femtogram", 1e-18, Dimension{0, 1, 0, 0, 0}},
	"attogram":  {"attogram", 1e-21, Dimension{0, 1, 0, 0, 0}},

	// SMALL MASS
	"carat": {"carat", 0.0002, Dimension{0, 1, 0, 0, 0}},
	"grain": {"grain", 0.00006479891, Dimension{0, 1, 0, 0, 0}},

	// BIBLICAL MASS
	"gerah":  {"gerah", 0.00057, Dimension{0, 1, 0, 0, 0}},
	"shekel": {"shekel", 0.0114, Dimension{0, 1, 0, 0, 0}},
	"mina":   {"mina", 0.57, Dimension{0, 1, 0, 0, 0}},
	"talent": {"talent", 34.2, Dimension{0, 1, 0, 0, 0}},

	// TIME
	"second":      {"second", 1, Dimension{0, 0, 1, 0, 0}},
	"millisecond": {"millisecond", 0.001, Dimension{0, 0, 1, 0, 0}},
	"microsecond": {"microsecond", 1e-6, Dimension{0, 0, 1, 0, 0}},
	"nanosecond":  {"nanosecond", 1e-9, Dimension{0, 0, 1, 0, 0}},
	"picosecond":  {"picosecond", 1e-12, Dimension{0, 0, 1, 0, 0}},
	"femtosecond": {"femtosecond", 1e-15, Dimension{0, 0, 1, 0, 0}},
	"attosecond":  {"attosecond", 1e-18, Dimension{0, 0, 1, 0, 0}},
	"minute":      {"minute", 60, Dimension{0, 0, 1, 0, 0}},
	"hour":        {"hour", 3600, Dimension{0, 0, 1, 0, 0}},
	"day":         {"day", 86400, Dimension{0, 0, 1, 0, 0}},
	"week":        {"week", 604800, Dimension{0, 0, 1, 0, 0}},
	"month":       {"month", 2629743.83, Dimension{0, 0, 1, 0, 0}},
	"year":        {"year", 31556926, Dimension{0, 0, 1, 0, 0}},

	// TEMPERATURE
	"kelvin":     {"kelvin", 1, Dimension{0, 0, 0, 0, 1}},
	"celsius":    {"celsius", 1, Dimension{0, 0, 0, 0, 1}},
	"fahrenheit": {"fahrenheit", 1, Dimension{0, 0, 0, 0, 1}},
	"rankine":    {"rankine", 1, Dimension{0, 0, 0, 0, 1}},

	// SPEED
	"mps":  {"mps", 1, Dimension{1, 0, -1, 0, 0}},
	"kph":  {"kph", 0.277777778, Dimension{1, 0, -1, 0, 0}},
	"mph":  {"mph", 0.44704, Dimension{1, 0, -1, 0, 0}},
	"knot": {"knot", 0.514444, Dimension{1, 0, -1, 0, 0}},

	// FORCE
	"newton":      {"newton", 1, Dimension{1, 1, -2, 0, 0}},
	"pound_force": {"pound_force", 4.4482216152605, Dimension{1, 1, -2, 0, 0}},

	// ENERGY
	"joule": {"joule", 1, Dimension{2, 1, -2, 0, 0}},
	"kJ":    {"kJ", 1000, Dimension{2, 1, -2, 0, 0}},
	"btu":   {"btu", 1055.05585, Dimension{2, 1, -2, 0, 0}},

	// PRESSURE
	"pascal": {"pascal", 1, Dimension{-1, 1, -2, 0, 0}},
	"bar":    {"bar", 100000, Dimension{-1, 1, -2, 0, 0}},
	"psi":    {"psi", 6894.757, Dimension{-1, 1, -2, 0, 0}},

	// VOLUME
	"cubic_meter": {"cubic_meter", 1, Dimension{3, 0, 0, 0, 0}},
	"liter":       {"liter", 0.001, Dimension{3, 0, 0, 0, 0}},
	"milliliter":  {"milliliter", 0.000001, Dimension{3, 0, 0, 0, 0}},

	"cubic_inch": {"cubic_inch", 0.000016387064, Dimension{3, 0, 0, 0, 0}},
	"cubic_foot": {"cubic_foot", 0.0283168466, Dimension{3, 0, 0, 0, 0}},
	"cubic_yard": {"cubic_yard", 0.764554858, Dimension{3, 0, 0, 0, 0}},

	"us_gallon": {"us_gallon", 0.003785411784, Dimension{3, 0, 0, 0, 0}},
	"uk_gallon": {"uk_gallon", 0.00454609, Dimension{3, 0, 0, 0, 0}},

	"us_quart": {"us_quart", 0.000946352946, Dimension{3, 0, 0, 0, 0}},
	"uk_quart": {"uk_quart", 0.0011365225, Dimension{3, 0, 0, 0, 0}},

	"us_pint": {"us_pint", 0.000473176473, Dimension{3, 0, 0, 0, 0}},
	"uk_pint": {"uk_pint", 0.00056826125, Dimension{3, 0, 0, 0, 0}},

	// BIBLICAL VOLUME
	"log":   {"log", 0.000305, Dimension{3, 0, 0, 0, 0}},
	"cab":   {"cab", 0.00122, Dimension{3, 0, 0, 0, 0}},
	"omer":  {"omer", 0.0022, Dimension{3, 0, 0, 0, 0}},
	"seah":  {"seah", 0.0073, Dimension{3, 0, 0, 0, 0}},
	"ephah": {"ephah", 0.022, Dimension{3, 0, 0, 0, 0}},
	"bath":  {"bath", 0.022, Dimension{3, 0, 0, 0, 0}},
	"homer": {"homer", 0.22, Dimension{3, 0, 0, 0, 0}},

	// ANGLE
	"radian":    {"radian", 1, Dimension{0, 0, 0, 0, 0}},
	"degree":    {"degree", 0.017453292519943295, Dimension{0, 0, 0, 0, 0}},
	"arcminute": {"arcminute", 0.0002908882086657216, Dimension{0, 0, 0, 0, 0}},
	"arcsecond": {"arcsecond", 0.00000484813681109536, Dimension{0, 0, 0, 0, 0}},
	"gradian":   {"gradian", 0.015707963267948967, Dimension{0, 0, 0, 0, 0}},
	"turn":      {"turn", 6.283185307179586, Dimension{0, 0, 0, 0, 0}},

	// AREA
	"square_meter":     {"square_meter", 1, Dimension{2, 0, 0, 0, 0}},
	"square_kilometer": {"square_kilometer", 1000000, Dimension{2, 0, 0, 0, 0}},
	"square_mile":      {"square_mile", 2589988.110336, Dimension{2, 0, 0, 0, 0}},
	"square_yard":      {"square_yard", 0.83612736, Dimension{2, 0, 0, 0, 0}},
	"square_foot":      {"square_foot", 0.09290304, Dimension{2, 0, 0, 0, 0}},
	"square_inch":      {"square_inch", 0.00064516, Dimension{2, 0, 0, 0, 0}},

	"acre":    {"acre", 4046.8564224, Dimension{2, 0, 0, 0, 0}},
	"hectare": {"hectare", 10000, Dimension{2, 0, 0, 0, 0}},

	// SUB-SQUARE-METER AREA
	"square_decimeter":  {"square_decimeter", 0.01, Dimension{2, 0, 0, 0, 0}},
	"square_centimeter": {"square_centimeter", 0.0001, Dimension{2, 0, 0, 0, 0}},
	"square_millimeter": {"square_millimeter", 0.000001, Dimension{2, 0, 0, 0, 0}},
	"square_micrometer": {"square_micrometer", 1e-12, Dimension{2, 0, 0, 0, 0}},
	"square_nanometer":  {"square_nanometer", 1e-18, Dimension{2, 0, 0, 0, 0}},
	"square_picometer":  {"square_picometer", 1e-24, Dimension{2, 0, 0, 0, 0}},

	// BIBLICAL AREA
	"yoke": {"yoke", 2500, Dimension{2, 0, 0, 0, 0}},

	// POWER
	"watt":         {"watt", 1, Dimension{2, 1, -3, 0, 0}},
	"kilowatt":     {"kilowatt", 1000, Dimension{2, 1, -3, 0, 0}},
	"megawatt":     {"megawatt", 1e6, Dimension{2, 1, -3, 0, 0}},
	"gigawatt":     {"gigawatt", 1e9, Dimension{2, 1, -3, 0, 0}},
	"horsepower":   {"horsepower", 745.7, Dimension{2, 1, -3, 0, 0}},
	"btu_per_hour": {"btu_per_hour", 0.29307107, Dimension{2, 1, -3, 0, 0}},

	// FREQUENCY
	"hertz":     {"hertz", 1, Dimension{0, 0, -1, 0, 0}},
	"kilohertz": {"kilohertz", 1000, Dimension{0, 0, -1, 0, 0}},
	"megahertz": {"megahertz", 1e6, Dimension{0, 0, -1, 0, 0}},
	"gigahertz": {"gigahertz", 1e9, Dimension{0, 0, -1, 0, 0}},
	"rpm":       {"rpm", 0.104719755, Dimension{0, 0, -1, 0, 0}},

	// ELECTRIC CURRENT
	"ampere":      {"ampere", 1, Dimension{0, 0, 0, 1, 0}},
	"milliampere": {"milliampere", 0.001, Dimension{0, 0, 0, 1, 0}},
	"microampere": {"microampere", 1e-6, Dimension{0, 0, 0, 1, 0}},
	"kiloampere":  {"kiloampere", 1000, Dimension{0, 0, 0, 1, 0}},

	// VOLTAGE
	// V = M L² T⁻³ I⁻¹
	"volt":      {"volt", 1, Dimension{2, 1, -3, -1, 0}},
	"millivolt": {"millivolt", 0.001, Dimension{2, 1, -3, -1, 0}},
	"kilovolt":  {"kilovolt", 1000, Dimension{2, 1, -3, -1, 0}},

	// RESISTANCE
	// Ω = M L² T⁻³ I⁻²
	"ohm":     {"ohm", 1, Dimension{2, 1, -3, -2, 0}},
	"kiloohm": {"kiloohm", 1000, Dimension{2, 1, -3, -2, 0}},
	"megaohm": {"megaohm", 1e6, Dimension{2, 1, -3, -2, 0}},

	// CAPACITANCE
	// F = M⁻¹ L⁻² T⁴ I²
	"farad":      {"farad", 1, Dimension{-2, -1, 4, 2, 0}},
	"microfarad": {"microfarad", 1e-6, Dimension{-2, -1, 4, 2, 0}},
	"nanofarad":  {"nanofarad", 1e-9, Dimension{-2, -1, 4, 2, 0}},

	// INDUCTANCE
	// H = M L² T⁻² I⁻²
	"henry":      {"henry", 1, Dimension{2, 1, -2, -2, 0}},
	"millihenry": {"millihenry", 0.001, Dimension{2, 1, -2, -2, 0}},

	// MAGNETIC FLUX
	// Wb = M L² T⁻² I⁻¹
	"weber": {"weber", 1, Dimension{2, 1, -2, -1, 0}},

	// MAGNETIC FIELD
	// T = M T⁻² I⁻¹
	"tesla": {"tesla", 1, Dimension{0, 1, -2, -1, 0}},
	"gauss": {"gauss", 1e-4, Dimension{0, 1, -2, -1, 0}},
}
