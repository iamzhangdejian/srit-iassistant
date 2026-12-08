// Package tts defines the interface for Text-to-Speech model operations.
package tts

import (
	"context"
)

// SynthesisRequest is one text to synthesize.
type SynthesisRequest struct {
	// Text is the text to synthesize.
	Text string
	// Voice is the voice ID (e.g. "alloy", "echo", "fable").
	Voice string
	// Speed is the speaking rate, 0.25 to 4.0, default 1.0.
	Speed float64
	// Format is the output audio format: "mp3", "opus", "aac", "flac", "wav", "pcm".
	Format string
}

// SynthesisResult holds the synthesized audio.
type SynthesisResult struct {
	// Audio is the raw audio bytes.
	Audio []byte
	// Format is the audio format returned.
	Format string
	// Duration is the audio length in seconds when known, 0 otherwise.
	Duration float64
}

// TTS defines the interface for Text-to-Speech model operations.
type TTS interface {
	// Synthesize sends text to the TTS model and returns the synthesized audio.
	Synthesize(ctx context.Context, req *SynthesisRequest) (*SynthesisResult, error)

	// GetModelName returns the human-readable model name.
	GetModelName() string

	// GetModelID returns the model ID.
	GetModelID() string
}

// Voice represents a TTS voice option.
type Voice struct {
	// ID is the voice identifier (e.g. "alloy").
	ID string
	// Name is the human-readable voice name.
	Name string
	// Language is the ISO 639-1 language code.
	Language string
	// Gender is "male", "female", or "neutral".
	Gender string
}
