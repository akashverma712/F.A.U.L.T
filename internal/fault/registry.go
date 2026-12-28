package fault

func RegisterDefaults(engine *Engine) {
	engine.Register(TypeCPU, &CPUFault{})
	engine.Register(TypeMemory, &MemoryFault{})
	engine.Register(TypeNetwork, &NetworkFault{})
}
