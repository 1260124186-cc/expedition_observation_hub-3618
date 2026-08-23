package domain

import "errors"

var (
	ErrInvalidObservation    = errors.New("invalid observation")
	ErrObservationExists     = errors.New("observation already exists")
	ErrObservationNotFound   = errors.New("observation not found")
	ErrInvalidClassification = errors.New("invalid classification")
	ErrInvalidTransition     = errors.New("invalid observation transition")
	ErrInvalidFilter         = errors.New("invalid catalog filter")
)
