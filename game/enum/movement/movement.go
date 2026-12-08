package movement

type Mode string

const (
	None                   Mode = "None"
	Diagonal               Mode = "Diagonal"
	BiasedDiagonal         Mode = "Biased Diagonal"
	ReversedDiagonal       Mode = "Reversed Diagonal"
	BiasedReversedDiagonal Mode = "Biased Reversed Diagonal"
	HybridDiagonal         Mode = "Hybrid Diagonal"
)
