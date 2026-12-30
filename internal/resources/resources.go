package resources

type Resources struct {
	Cpu int32
	Gpu int32
	Ram int32
}

func (r Resources) Fits(required Resources) bool {
	if required.Cpu <= r.Cpu && required.Gpu <= r.Gpu && required.Ram <= r.Ram {
		return true
	}

	return false
}

func (r Resources) Add(other Resources) Resources {
	return Resources{
		Cpu: r.Cpu + other.Cpu,
		Gpu: r.Gpu + other.Gpu,
		Ram: r.Ram + other.Ram,
	}
}

func (r Resources) Subtract(other Resources) Resources {
	return Resources{
		Cpu: r.Cpu - other.Cpu,
		Gpu: r.Gpu - other.Gpu,
		Ram: r.Ram - other.Ram,
	}
}
