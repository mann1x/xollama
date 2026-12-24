package engine

// FeatureBatchBound says the engine takes -b without -ub as a bound: for a MoE
// model whose experts do not all fit VRAM (the expert cache sized by the
// engine, one GPU) it picks the prompt chunk itself, 8192, 4096, 2048 or 1024,
// the largest that pays and never above -b, paid out of the expert cache inside
// --vram-target / --fit. Other models take the engine's older measured table
// from spare VRAM, never above -b. -ub given is forced, as before. opencoti row
// 57.168, slotted for c14 r35 (mail #3232).
const FeatureBatchBound = "fit_ubatch_batch_bound_v1"

// HasBatchBound reports whether the pinned engine declares FeatureBatchBound.
func HasBatchBound() bool {
	pin, err := loadPin()
	if err != nil {
		return false
	}
	return pin.HasFeature(FeatureBatchBound)
}
