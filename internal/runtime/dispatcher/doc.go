// Package dispatcher owns the bounded in-process job queue and worker goroutines.
// Workers call application inbound ports; channels are transient notifications,
// while PostgreSQL remains the durable source of pending work.
package dispatcher
