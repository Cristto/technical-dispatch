package technician

// AvailabilityNotifier asks the pending-job recovery process to rescan after a
// technician becomes eligible. Notifications are transient hints; periodic scans
// remain responsible for recovering work if a hint is missed. Implementations
// should return immediately and must not contain pending-job data.
type AvailabilityNotifier interface {
	NotifyAvailabilityChange()
}
