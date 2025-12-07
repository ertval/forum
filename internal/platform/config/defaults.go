// Package config provides configuration management for the forum application.
package config

// DefaultMaxImageSize is the default maximum image size in bytes (20MB decimal).
// This constant is used in tests to avoid calling Load() repeatedly.
// Value: 20 * 1000 * 1000 = 20,000,000 bytes (20MB decimal, not binary MiB)
const DefaultMaxImageSize int64 = 20 * 1000 * 1000
