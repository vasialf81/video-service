package entity

type VideoProcessingStatus int

const (
	VideoInProcessing VideoProcessingStatus = iota
	VideoProcessed
)
